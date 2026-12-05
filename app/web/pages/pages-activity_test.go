package pages

import (
	"context"
	"strings"
	"testing"

	g "roommates/internal/config"
	"roommates/internal/locales"
	"roommates/internal/services"
	"roommates/internal/utils"

	"github.com/invopop/ctxi18n"
	"github.com/jackc/pgx/v5/pgtype"
)

// taking an unassigned chore names no one it was taken from
func TestActivityTextTakenFromNobody(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	mari, jaan := "Mari", "Jaan"
	row := services.ActivityRow{
		ID:              pgtype.UUID{},
		ActorID:         pgtype.UUID{},
		ActorName:       &mari,
		Kind:            g.ActChoreTaken,
		SubjectID:       pgtype.UUID{},
		TargetUserID:    pgtype.UUID{},
		TargetName:      nil,
		Title:           "Trash",
		AmountCents:     nil,
		Currency:        nil,
		CreatedAt:       pgtype.Timestamptz{},
		ExpenseExists:   false,
		ListExists:      false,
		NoteExists:      false,
		FileExists:      false,
		RecurringExists: false,
		ChoreExists:     true,
		EventExists:     false,
	}
	viewer := services.Membership{
		UserID:             pgtype.UUID{Bytes: [16]byte{9}, Valid: true},
		HouseholdID:        pgtype.UUID{},
		Role:               "",
		Currency:           "",
		DeletedAt:          pgtype.Timestamptz{},
		UnreadMessages:     0,
		PendingSettlements: 0,
	}
	someone := utils.T(ctx, locales.LK_ActivitySomeone)
	if got := activityText(
		ctx,
		viewer,
		row,
	); strings.Contains(got, someone) ||
		!strings.Contains(got, "Trash") {
		t.Errorf("from nobody: %q", got)
	}
	row.TargetUserID, row.TargetName = pgtype.UUID{Bytes: [16]byte{2}, Valid: true}, &jaan
	if got := activityText(ctx, viewer, row); !strings.Contains(got, jaan) {
		t.Errorf("from Jaan: %q", got)
	}
}

// the viewer's own rows read "You ...", so each kind needs a different sentence for them
func TestActivityKeysHaveBothVariants(t *testing.T) {
	t.Parallel()
	for kind, k := range activityKeys {
		if k.them == "" || k.you == "" || k.you == k.them {
			t.Errorf("%s: them %q, you %q", kind, k.them, k.you)
		}
	}
}
