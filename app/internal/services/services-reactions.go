package services

import (
	"context"
	"errors"
	"unicode"
	"unicode/utf8"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	maxReactionRunes = 16
	maxReactionBytes = 64
	// firstNonLatinRune is the copyright sign, the first rune past plain text; every emoji has one
	firstNonLatinRune = 0xA9
)

// Reaction is one emoji under a message with who gave it
type Reaction struct {
	Emoji string
	Count int
	// Mine is true when the viewer gave it
	Mine  bool
	Names []string
}

// validReaction is the trust boundary for the emoji of a reaction: a short run of symbols,
// not text, so a form cannot store words or markup in its place
func validReaction(s string) bool {
	if s == "" || len(s) > maxReactionBytes || !utf8.ValidString(s) ||
		utf8.RuneCountInString(s) > maxReactionRunes {
		return false
	}
	symbol := false
	for _, r := range s {
		switch {
		case unicode.IsSpace(r) || unicode.IsControl(r):
			return false
		case r < utf8.RuneSelf && r != '#' && r != '*' && (r < '0' || r > '9'):
			return false
		case r >= firstNonLatinRune:
			symbol = true
		}
	}
	return symbol
}

// ToggleReaction removes the actor's emoji from the message, or adds it when it is not there,
// [g.ErrorInvalidInput] unless emoji is a short run of symbols,
// [g.ErrorNotFound] when the message is not (or no longer) in the actor's household
func (s *DefaultService) ToggleReaction(
	ctx context.Context,
	actor Membership,
	messageID pgtype.UUID,
	emoji string,
) error {
	if !validReaction(emoji) {
		return g.ErrorInvalidInput
	}
	err := s.inTx(ctx, func(q *dbqueries.Queries) error {
		n, err := q.DeleteReaction(ctx, dbqueries.DeleteReactionParams{
			MessageID:   messageID,
			HouseholdID: actor.HouseholdID,
			UserID:      actor.UserID,
			Emoji:       emoji,
		})
		if err != nil || n > 0 {
			return err
		}
		return q.InsertReaction(ctx, dbqueries.InsertReactionParams{
			MessageID:   messageID,
			HouseholdID: actor.HouseholdID,
			UserID:      actor.UserID,
			Emoji:       emoji,
		})
	})
	var pgErr *pgconn.PgError
	// the composite key refuses a message of another household or one just deleted
	if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
		return g.ErrorNotFound
	}
	return err
}

// groupReactions sets the Reactions of the messages from rows, which come in the order given
func groupReactions(
	messages []Message,
	rows []dbqueries.ListMessageReactionsRow,
	viewer pgtype.UUID,
) {
	index := make(map[pgtype.UUID]map[string]int, len(messages))
	byID := make(map[pgtype.UUID]*Message, len(messages))
	for i := range messages {
		byID[messages[i].ID] = &messages[i]
	}
	for _, r := range rows {
		m := byID[r.MessageID]
		if m == nil {
			continue
		}
		if index[r.MessageID] == nil {
			index[r.MessageID] = map[string]int{}
		}
		i, ok := index[r.MessageID][r.Emoji]
		if !ok {
			i = len(m.Reactions)
			index[r.MessageID][r.Emoji] = i
			m.Reactions = append(
				m.Reactions,
				Reaction{Emoji: r.Emoji, Count: 0, Mine: false, Names: nil},
			)
		}
		re := &m.Reactions[i]
		re.Count++
		re.Mine = re.Mine || r.UserID == viewer
		re.Names = append(re.Names, r.Username)
	}
}
