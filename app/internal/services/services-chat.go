package services

import (
	"context"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/push"
	"roommates/internal/routes"
	"roommates/internal/utils"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	MaxMessageLength = 4000
	// MaxMessageFiles is how many files one message can carry
	MaxMessageFiles = 10
	// ChatPageSize is how many messages the chat shows, older ones are a link away
	ChatPageSize = 50
)

// Upload is a file sent with a form
type Upload struct {
	Name string
	Body io.ReadSeeker
	Size int64
}

type MessageFile = dbqueries.ListMessageFilesRow

// Message is a chat message with its files
type Message struct {
	dbqueries.ListMessagesRow
	Files     []MessageFile
	Reactions []Reaction
	// LastFiles is how many files go with the message when it is deleted
	LastFiles int
}

// Chat is a page of messages, newest first
type Chat struct {
	Messages []Message
	// HasOlder is true when messages older than the last one exist
	HasOlder bool
}

// ReplyPreview is the quote of a message being answered
type ReplyPreview = dbqueries.GetReplyPreviewRow

// GetReplyPreview returns [g.ErrorNotFound] if the message is not in the actor's household
func (s *DefaultService) GetReplyPreview(
	ctx context.Context,
	actor Membership,
	messageID pgtype.UUID,
) (ReplyPreview, error) {
	p, err := s.db.GetReplyPreview(
		ctx,
		dbqueries.GetReplyPreviewParams{ID: messageID, HouseholdID: actor.HouseholdID},
	)
	return p, noRowsAs(err, g.ErrorNotFound)
}

// PostMessage sends body with up to [MaxMessageFiles] new files and references to existing ones
// as an answer to replyTo when it is valid,
// [g.ErrorInvalidInput] when body, files and refs are all missing, there are too many of them,
// body is longer than [MaxMessageLength] or a reference is to a file the household cannot see,
// [g.ErrorNotFound] when replyTo is not (or no longer) in the actor's household,
// file errors are those of [DefaultService.UploadFile]
func (s *DefaultService) PostMessage(
	ctx context.Context,
	actor Membership,
	body string,
	replyTo pgtype.UUID,
	files []Upload,
	refs []pgtype.UUID,
) error {
	// forms send CRLF but maxlength counts a line break once
	body = strings.TrimSpace(strings.ReplaceAll(body, "\r\n", "\n"))
	if (body == "" && len(files)+len(refs) == 0) || len(files)+len(refs) > MaxMessageFiles ||
		utf8.RuneCountInString(body) > MaxMessageLength {
		return g.ErrorInvalidInput
	}
	// the contents first, so the message and its files appear together or not at all
	stored := make([]storedFile, 0, len(files))
	for _, file := range files {
		f, err := s.storeUpload(ctx, actor, file)
		if err != nil {
			s.discardStored(ctx, stored...)
			return err
		}
		stored = append(stored, f)
	}
	err := s.inTx(ctx, func(q *dbqueries.Queries) error {
		messageID, err := q.InsertMessage(ctx, dbqueries.InsertMessageParams{
			HouseholdID: actor.HouseholdID,
			AuthorID:    actor.UserID,
			Body:        body,
			ReplyToID:   replyTo,
		})
		if err != nil {
			return err
		}
		t := FileTarget{
			NoteID:         pgtype.UUID{},
			ListID:         pgtype.UUID{},
			ShoppingItemID: pgtype.UUID{},
			ExpenseID:      pgtype.UUID{},
			MessageID:      messageID,
			EventID:        pgtype.UUID{},
		}
		for _, f := range stored {
			if _, err := insertStoredFile(ctx, q, actor, t, f); err != nil {
				return err
			}
		}
		if len(refs) == 0 {
			return nil
		}
		n, err := q.InsertMessageFileRefs(ctx, dbqueries.InsertMessageFileRefsParams{
			MessageID:   messageID,
			FileIds:     refs,
			HouseholdID: actor.HouseholdID,
		})
		if err == nil && n != int64(len(refs)) {
			return g.ErrorInvalidInput
		}
		return err
	})
	if err != nil {
		s.discardStored(ctx, stored...)
		var pgErr *pgconn.PgError
		// the foreign key keeps replies in the household,
		// the answered message may also just be deleted
		if replyTo.Valid && errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
			return g.ErrorNotFound
		}
		return err
	}
	s.notifyChat(ctx, actor, body)
	return nil
}

// notifyChat tells the other members about a new message
func (s *DefaultService) notifyChat(ctx context.Context, actor Membership, body string) {
	members, err := s.db.ListActiveMembers(ctx, actor.HouseholdID)
	if err != nil {
		// the message is sent, only the notifications are missing
		log.Error().Err(err).Msg("could not list members for chat push")
		return
	}
	ids := make([]pgtype.UUID, 0, len(members))
	for _, m := range members {
		if m.UserID != actor.UserID {
			ids = append(ids, m.UserID)
		}
	}
	s.notifyAsync(
		ctx,
		actor,
		g.NotifyChat,
		ids,
		func(ctx context.Context, _ pgtype.UUID, author, household string) push.Message {
			text := pushPreview(body)
			if text == "" {
				text = utils.T(ctx, locales.LK_PushChatFile)
			}
			return push.Message{
				Title: utils.T(ctx, locales.LK_PushChatTitle, author, household),
				Body:  text,
				URL:   routes.URL(routes.Chat, actor.HouseholdID),
				// a new message replaces the notification of the previous one
				Tag: "chat-" + actor.HouseholdID.String(),
			}
		},
	)
}

// ListChat returns [ChatPageSize] messages older than before, or the newest for a zero
// Cursor, and then also marks the chat read
func (s *DefaultService) ListChat(
	ctx context.Context,
	actor Membership,
	before Cursor,
) (Chat, error) {
	return s.SearchChat(ctx, actor, before, "")
}

// SearchChat is [DefaultService.ListChat] of the messages with q in their text (in any case),
// a search does not mark the chat read
func (s *DefaultService) SearchChat(
	ctx context.Context,
	actor Membership,
	before Cursor,
	q string,
) (Chat, error) {
	q = strings.TrimSpace(q)
	rows, err := s.db.ListMessages(ctx, dbqueries.ListMessagesParams{
		HouseholdID: actor.HouseholdID,
		BeforeAt:    before.At,
		BeforeID:    before.ID,
		Q:           q,
		MaxCount:    ChatPageSize + 1,
	})
	if err != nil {
		return Chat{}, err
	}
	c := Chat{Messages: make([]Message, 0, len(rows)), HasOlder: len(rows) > ChatPageSize}
	ids := make([]pgtype.UUID, 0, len(rows))
	for _, r := range rows[:min(len(rows), ChatPageSize)] {
		c.Messages = append(
			c.Messages,
			Message{ListMessagesRow: r, Files: nil, Reactions: nil, LastFiles: 0},
		)
		ids = append(ids, r.ID)
	}
	files, err := s.db.ListMessageFiles(ctx, dbqueries.ListMessageFilesParams{
		HouseholdID: actor.HouseholdID,
		MessageIds:  ids,
		UserID:      actor.UserID,
	})
	if err != nil {
		return Chat{}, err
	}
	byMessage := make(map[pgtype.UUID][]MessageFile, len(files))
	for _, f := range files {
		byMessage[f.MessageID] = append(byMessage[f.MessageID], f)
	}
	for i := range c.Messages {
		c.Messages[i].Files = byMessage[c.Messages[i].ID]
		for _, f := range c.Messages[i].Files {
			if f.LastRef {
				c.Messages[i].LastFiles++
			}
		}
	}
	reactions, err := s.db.ListMessageReactions(ctx, dbqueries.ListMessageReactionsParams{
		HouseholdID: actor.HouseholdID,
		MessageIds:  ids,
	})
	if err != nil {
		return Chat{}, err
	}
	groupReactions(c.Messages, reactions, actor.UserID)
	if !before.At.Valid && q == "" {
		if err := s.db.MarkChatRead(
			ctx,
			dbqueries.MarkChatReadParams{HouseholdID: actor.HouseholdID, UserID: actor.UserID},
		); err != nil {
			return Chat{}, err
		}
		err = s.db.NotifyChatRead(ctx, actor.HouseholdID)
	}
	return c, err
}

// DeleteMessage returns [g.ErrorNotFound] unless the actor wrote the message
func (s *DefaultService) DeleteMessage(
	ctx context.Context,
	actor Membership,
	messageID pgtype.UUID,
) error {
	return rowsAffected(s.db.DeleteMessage(ctx, dbqueries.DeleteMessageParams{
		ID:          messageID,
		HouseholdID: actor.HouseholdID,
		AuthorID:    actor.UserID,
	}))
}
