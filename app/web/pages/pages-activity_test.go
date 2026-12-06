package pages

import (
	"context"
	"strings"
	"testing"
	"time"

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

// every kind the page words has an icon of its own, not the "activity" one
func TestActivityIconsCoverKinds(t *testing.T) {
	t.Parallel()
	for kind := range activityKeys {
		if _, ok := activityIcons[kind]; !ok {
			t.Errorf("%s has no icon", kind)
		}
	}
	if got := activityIcon("nope"); got != SectionActivity {
		t.Errorf("unknown kind icon %q", got)
	}
}

func TestActivityDays(t *testing.T) {
	t.Parallel()
	tallinn, err := time.LoadLocation("Europe/Tallinn")
	if err != nil {
		t.Fatal(err)
	}
	row := func(at time.Time) services.ActivityRow {
		var r services.ActivityRow
		r.CreatedAt = pgtype.Timestamptz{Time: at, InfinityModifier: pgtype.Finite, Valid: true}
		return r
	}
	// 22:30 UTC on the 5th is 00:30 on the 6th in Tallinn (UTC+2 in winter)
	late := row(time.Date(2026, 12, 5, 22, 30, 0, 0, time.UTC))
	early := row(time.Date(2026, 12, 6, 7, 0, 0, 0, time.UTC))
	older := row(time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC))
	rows := []services.ActivityRow{early, late, older}
	sixth := time.Date(2026, 12, 6, 9, 0, 0, 0, tallinn)
	tests := []struct {
		name      string
		rows      []services.ActivityRow
		continues time.Time
		sizes     []int
		headings  []bool
	}{
		{"empty", nil, time.Time{}, nil, nil},
		{"two days", rows, time.Time{}, []int{2, 1}, []bool{true, true}},
		{"continues the first day", rows, sixth, []int{2, 1}, []bool{false, true}},
		{"continues another day", rows, sixth.AddDate(0, 0, -3), []int{2, 1}, []bool{true, true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			days := activityDays(tt.rows, tallinn, tt.continues)
			if len(days) != len(tt.sizes) {
				t.Fatalf("%d days, want %d", len(days), len(tt.sizes))
			}
			for i, d := range days {
				if len(d.Rows) != tt.sizes[i] || d.Heading != tt.headings[i] {
					t.Errorf("day %d: %d rows, heading %v", i, len(d.Rows), d.Heading)
				}
			}
		})
	}
}

// a later page's rows of a day already shown join that day's list, under its band
func TestActivityListContinuesDay(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	row := func(at time.Time) services.ActivityRow {
		var r services.ActivityRow
		r.Kind = g.ActNoteCreated
		r.CreatedAt = pgtype.Timestamptz{Time: at, InfinityModifier: pgtype.Finite, Valid: true}
		return r
	}
	rows := []services.ActivityRow{
		row(time.Date(2026, 12, 6, 7, 0, 0, 0, time.UTC)),
		row(time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)),
	}
	today := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	var actor services.Membership
	render := func(continues time.Time) string {
		var b strings.Builder
		err := activityList(actor, rows, false, time.UTC, continues, today).Render(ctx, &b)
		if err != nil {
			t.Fatal(err)
		}
		return b.String()
	}

	first := render(time.Time{})
	if strings.Contains(first, "hx-swap-oob") || strings.Count(first, "<h2") != 2 ||
		!strings.Contains(first, `id="activity-day-2026-12-06"`) {
		t.Errorf("first page: %s", first)
	}
	more := render(today)
	if !strings.Contains(more, `hx-swap-oob="beforeend:#activity-day-2026-12-06"`) ||
		strings.Contains(more, `id="activity-day-2026-12-06"`) ||
		strings.Count(more, "<h2") != 1 {
		t.Errorf("continuing page: %s", more)
	}
}

func TestActivityDayHeading(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	today := time.Date(2026, 12, 6, 15, 0, 0, 0, time.UTC)
	for _, tt := range []struct {
		day  time.Time
		want string
	}{
		{today, utils.T(ctx, locales.LK_ChoresDueToday)},
		{today.AddDate(0, 0, -1), "Yesterday"},
		{today.AddDate(0, 0, -3), "Thursday"},
	} {
		if got := activityDayHeading(ctx, choreDay(tt.day), today); got != tt.want {
			t.Errorf("%v: %q, want %q", tt.day, got, tt.want)
		}
	}
}
