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

// "for X" follows the assignee id, an erased assignee's empty name still gets it
func TestChoreLogLineForOther(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	former := utils.MemberName(ctx, "")
	entry := func(assignee string, forOther bool) services.ChoreLogEntry {
		return services.ChoreLogEntry{
			Kind:             g.ChoreDone,
			UserName:         "Mari",
			AssigneeName:     assignee,
			ForOther:         forOther,
			Due:              time.Time{},
			On:               time.Now(),
			ID:               pgtype.UUID{},
			NextAssigneeName: "",
			Undoable:         false,
		}
	}
	// a pass names whom it went to, one from before undo does not
	pass := services.ChoreLogEntry{
		Kind:             g.ChorePassed,
		UserName:         "Mari",
		AssigneeName:     "",
		ForOther:         false,
		Due:              time.Time{},
		On:               time.Now(),
		ID:               pgtype.UUID{},
		NextAssigneeName: "Jaan",
		Undoable:         false,
	}
	if got := choreLogLine(ctx, pass); !strings.Contains(got, "Jaan") {
		t.Errorf("pass: %q lacks Jaan", got)
	}
	pass.NextAssigneeName = ""
	if got := choreLogLine(
		ctx,
		pass,
	); strings.Contains(got, "Jaan") ||
		!strings.Contains(got, "Mari") {
		t.Errorf("old pass: %q", got)
	}
	if got := choreLogLine(ctx, entry("", true)); !strings.Contains(got, former) {
		t.Errorf("erased assignee: %q lacks %q", got, former)
	}
	if got := choreLogLine(ctx, entry("Jaan", true)); !strings.Contains(got, "Jaan") {
		t.Errorf("other assignee: %q lacks Jaan", got)
	}
	if got := choreLogLine(ctx, entry("Mari", false)); strings.Count(got, "Mari") != 1 {
		t.Errorf("own turn: %q names Mari twice", got)
	}
}

func TestChoreLogLineTaken(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), "en")
	if err != nil {
		t.Fatal(err)
	}
	take := services.ChoreLogEntry{
		Kind:             g.ChoreTaken,
		UserName:         "Mari",
		AssigneeName:     "Jaan",
		ForOther:         true,
		Due:              time.Time{},
		On:               time.Now(),
		ID:               pgtype.UUID{},
		NextAssigneeName: "",
		Undoable:         false,
	}
	if got := choreLogLine(
		ctx,
		take,
	); !strings.Contains(got, "Jaan") ||
		!strings.Contains(got, "Mari") {
		t.Errorf("take from Jaan: %q", got)
	}
	take.AssigneeName = ""
	if got := choreLogLine(
		ctx,
		take,
	); strings.Contains(got, "Jaan") ||
		!strings.Contains(got, "Mari") {
		t.Errorf("take from nobody: %q", got)
	}
}

func TestChoreCanPassAndTake(t *testing.T) {
	t.Parallel()
	meID, other := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	}
	me := services.Membership{
		UserID:             meID,
		HouseholdID:        pgtype.UUID{},
		Role:               "",
		Currency:           "",
		DeletedAt:          pgtype.Timestamptz{},
		UnreadMessages:     0,
		PendingSettlements: 0,
	}
	rota := []services.ChoreMember{
		{UserID: meID, Name: "", LastDone: nil},
		{UserID: other, Name: "", LastDone: nil},
	}
	chore := func(assignee pgtype.UUID, rotation string, members []services.ChoreMember) services.Chore {
		return services.Chore{
			ID:           pgtype.UUID{},
			Title:        "",
			Rotation:     rotation,
			Unit:         "",
			Every:        0,
			Weekdays:     nil,
			NextDue:      time.Time{},
			Today:        time.Time{},
			AssigneeID:   assignee,
			AssigneeName: "",
			Members:      members,
		}
	}
	for _, tc := range []struct {
		name      string
		c         services.Chore
		pass, get bool
	}{
		{"own turn", chore(me.UserID, g.RotationFixed, rota), true, false},
		{"someone else's turn", chore(other, g.RotationFixed, rota), false, true},
		{"nobody's turn", chore(pgtype.UUID{}, g.RotationFixed, rota), false, true},
		{"own turn, manual", chore(me.UserID, g.RotationManual, rota), false, false},
		{"own turn, rota of one", chore(me.UserID, g.RotationFixed, rota[:1]), false, false},
		{"manual, someone else's turn", chore(other, g.RotationManual, rota), false, true},
		{"not in the rota", chore(other, g.RotationFixed, rota[1:]), false, false},
	} {
		if got := choreCanPass(me, tc.c); got != tc.pass {
			t.Errorf("%s: choreCanPass got %v", tc.name, got)
		}
		if got := choreCanTake(me, tc.c); got != tc.get {
			t.Errorf("%s: choreCanTake got %v", tc.name, got)
		}
	}
}
