package services

import (
	"context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/routes"

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	MaxNoteTitleLength = 100
	MaxNoteBodyLength  = 20000
	// MaxNoteImages is how many images one save of a note can carry
	MaxNoteImages = 10
	// MaxNoteUploadBody is the largest request body of a note save:
	// the images and room for the text
	MaxNoteUploadBody = MaxNoteImages*MaxFileSize + 1<<20
)

type Note = dbqueries.GetNoteRow

// NoteInput is what the note form sends, Private is ignored when someone else edits the note
type NoteInput struct {
	Title   string
	BodyMD  string
	Private bool
}

// clean returns [g.ErrorInvalidInput] unless the title has 1..[MaxNoteTitleLength] runes
// and the body at most [MaxNoteBodyLength]
func (in NoteInput) clean() (NoteInput, string, error) {
	title, ok := trimToLength(in.Title, 1, MaxNoteTitleLength)
	// forms send CRLF but maxlength counts a line break once, so count and store LF;
	// trailing spaces end a markdown line break, only drop trailing newlines
	body := strings.TrimRight(strings.ReplaceAll(in.BodyMD, "\r\n", "\n"), "\n")
	if !ok || utf8.RuneCountInString(body) > MaxNoteBodyLength {
		return in, "", g.ErrorInvalidInput
	}
	visibility := g.NoteVisibilityHousehold
	if in.Private {
		visibility = g.NoteVisibilityPrivate
	}
	return NoteInput{Title: title, BodyMD: body, Private: in.Private}, visibility, nil
}

// storeNoteImages stores images, [g.ErrorTooManyFiles] when there are too many
// and [g.ErrorNotImage] when one is not an image,
// file errors are those of [DefaultService.UploadFile]
func (s *DefaultService) storeNoteImages(
	ctx context.Context,
	actor Membership,
	images []Upload,
) ([]storedFile, error) {
	if len(images) > MaxNoteImages {
		return nil, g.ErrorTooManyFiles
	}
	stored := make([]storedFile, 0, len(images))
	for _, image := range images {
		f, err := s.storeUpload(ctx, actor, image)
		if err == nil && !ImageMimes[f.mime] {
			s.discardStored(ctx, f)
			err = g.ErrorNotImage
		}
		if err != nil {
			s.discardStored(ctx, stored...)
			return nil, err
		}
		stored = append(stored, f)
	}
	return stored, nil
}

// attachNoteImages attaches stored to the note and points the body's placeholders at the files
func attachNoteImages(
	ctx context.Context,
	q *dbqueries.Queries,
	actor Membership,
	noteID pgtype.UUID,
	body string,
	stored []storedFile,
) error {
	if len(stored) == 0 {
		return nil
	}
	t := FileTarget{
		NoteID:         noteID,
		ListID:         pgtype.UUID{},
		ShoppingItemID: pgtype.UUID{},
		ExpenseID:      pgtype.UUID{},
		MessageID:      pgtype.UUID{},
		EventID:        pgtype.UUID{},
	}
	urls := make([]string, len(stored))
	for i, f := range stored {
		fileID, err := insertStoredFile(ctx, q, actor, t, f)
		if err != nil {
			return err
		}
		urls[i] = routes.URL(routes.FileRaw, actor.HouseholdID, fileID)
	}
	body = rewriteImagePlaceholders(body, urls)
	if utf8.RuneCountInString(body) > MaxNoteBodyLength {
		return g.ErrorInvalidInput
	}
	return q.UpdateNoteBody(
		ctx,
		dbqueries.UpdateNoteBodyParams{BodyMd: body, ID: noteID, HouseholdID: actor.HouseholdID},
	)
}

var imagePlaceholder = regexp.MustCompile(`\]\(attachment:(\d+)\)`)

// rewriteImagePlaceholders replaces ](attachment:N) with ](urls[N]),
// out-of-range ones stay as they are
func rewriteImagePlaceholders(body string, urls []string) string {
	return imagePlaceholder.ReplaceAllStringFunc(body, func(m string) string {
		n, err := strconv.Atoi(imagePlaceholder.FindStringSubmatch(m)[1])
		if err != nil || n >= len(urls) {
			return m
		}
		return "](" + urls[n] + ")"
	})
}

// CreateNote saves the note with images, placeholders ![name](attachment:N) in the body point
// at images[N], errors are those of [DefaultService.storeNoteImages]
func (s *DefaultService) CreateNote(
	ctx context.Context,
	actor Membership,
	in NoteInput,
	images []Upload,
) (pgtype.UUID, error) {
	in, visibility, err := in.clean()
	if err != nil {
		return pgtype.UUID{}, err
	}
	stored, err := s.storeNoteImages(ctx, actor, images)
	if err != nil {
		return pgtype.UUID{}, err
	}
	var id pgtype.UUID
	err = s.inTx(ctx, func(q *dbqueries.Queries) error {
		var err error
		id, err = q.InsertNote(ctx, dbqueries.InsertNoteParams{
			HouseholdID: actor.HouseholdID,
			AuthorID:    actor.UserID,
			Title:       in.Title,
			BodyMd:      in.BodyMD,
			Visibility:  visibility,
		})
		if err != nil {
			return err
		}
		if err := attachNoteImages(ctx, q, actor, id, in.BodyMD, stored); err != nil {
			return err
		}
		return logNote(ctx, q, actor, g.ActNoteCreated, id, in.Title, visibility)
	})
	if err != nil {
		s.discardStored(ctx, stored...)
		return pgtype.UUID{}, err
	}
	return id, nil
}

// logNote logs a note, but not a private one, its title is for its author only
func logNote(
	ctx context.Context,
	q *dbqueries.Queries,
	actor Membership,
	kind string,
	id pgtype.UUID,
	title, visibility string,
) error {
	if visibility == g.NoteVisibilityPrivate {
		return nil
	}
	return logActivity(
		ctx,
		q,
		actor,
		ActivityEntry{
			Kind:         kind,
			SubjectID:    id,
			TargetUserID: pgtype.UUID{},
			Title:        title,
			AmountCents:  nil,
			Currency:     "",
		},
	)
}

// ListNotes returns the household's notes and the actor's private ones, only those with q
// in the title or body (in any case) when q is not blank
func (s *DefaultService) ListNotes(
	ctx context.Context,
	actor Membership,
	q string,
) ([]dbqueries.ListNotesRow, error) {
	return s.db.ListNotes(ctx, dbqueries.ListNotesParams{
		HouseholdID: actor.HouseholdID,
		UserID:      actor.UserID,
		Q:           strings.TrimSpace(q),
	})
}

// GetNote returns [g.ErrorNotFound] if the note is not in the actor's household
// or is someone else's private one
func (s *DefaultService) GetNote(
	ctx context.Context,
	actor Membership,
	noteID pgtype.UUID,
) (Note, error) {
	n, err := s.db.GetNote(ctx, dbqueries.GetNoteParams{
		ID:          noteID,
		HouseholdID: actor.HouseholdID,
		UserID:      actor.UserID,
	})
	return n, noRowsAs(err, g.ErrorNotFound)
}

// UpdateNote overwrites the note, last write wins, images as in [DefaultService.CreateNote]
func (s *DefaultService) UpdateNote(
	ctx context.Context,
	actor Membership,
	noteID pgtype.UUID,
	in NoteInput,
	images []Upload,
) error {
	in, visibility, err := in.clean()
	if err != nil {
		return err
	}
	stored, err := s.storeNoteImages(ctx, actor, images)
	if err != nil {
		return err
	}
	err = s.inTx(ctx, func(q *dbqueries.Queries) error {
		if err := rowsAffected(q.UpdateNote(ctx, dbqueries.UpdateNoteParams{
			Title:       in.Title,
			BodyMd:      in.BodyMD,
			UserID:      actor.UserID,
			Visibility:  visibility,
			ID:          noteID,
			HouseholdID: actor.HouseholdID,
		})); err != nil {
			return err
		}
		// a member cannot make a note private, so the note's own visibility is the one that counts
		n, err := q.GetNote(
			ctx,
			dbqueries.GetNoteParams{
				ID:          noteID,
				HouseholdID: actor.HouseholdID,
				UserID:      actor.UserID,
			},
		)
		if err != nil {
			return err
		}
		if err := attachNoteImages(ctx, q, actor, noteID, in.BodyMD, stored); err != nil {
			return err
		}
		return logNote(ctx, q, actor, g.ActNoteEdited, noteID, in.Title, n.Visibility)
	})
	if err != nil {
		s.discardStored(ctx, stored...)
	}
	return err
}

func (s *DefaultService) SetNotePinned(
	ctx context.Context,
	actor Membership,
	noteID pgtype.UUID,
	pinned bool,
) error {
	return rowsAffected(s.db.SetNotePinned(ctx, dbqueries.SetNotePinnedParams{
		Pinned:      pinned,
		ID:          noteID,
		HouseholdID: actor.HouseholdID,
		UserID:      actor.UserID,
	}))
}

// DeleteNote returns [g.ErrorNotFound] unless the actor wrote the note
// or is an owner and the note is shared
func (s *DefaultService) DeleteNote(
	ctx context.Context,
	actor Membership,
	noteID pgtype.UUID,
) error {
	return s.inTx(ctx, func(q *dbqueries.Queries) error {
		n, err := q.GetNote(
			ctx,
			dbqueries.GetNoteParams{
				ID:          noteID,
				HouseholdID: actor.HouseholdID,
				UserID:      actor.UserID,
			},
		)
		if err != nil {
			return noRowsAs(err, g.ErrorNotFound)
		}
		if err := rowsAffected(q.DeleteNote(ctx, dbqueries.DeleteNoteParams{
			ID:          noteID,
			HouseholdID: actor.HouseholdID,
			AuthorID:    actor.UserID,
			IsOwner:     actor.Role == g.RoleOwner,
		})); err != nil {
			return err
		}
		return logNote(ctx, q, actor, g.ActNoteDeleted, noteID, n.Title, n.Visibility)
	})
}
