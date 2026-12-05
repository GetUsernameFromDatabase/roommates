package services

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/utils"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestChoreNextDue(t *testing.T) {
	t.Parallel()
	day := func(d int) time.Time { return time.Date(2026, 11, d, 0, 0, 0, 0, time.UTC) } // the 16th is a Monday
	monThu := weekdayBit(time.Monday) | weekdayBit(time.Thursday)
	every := func(n int16) *int16 { return &n }
	unit := func(u string) *string { return &u }
	for _, tc := range []struct {
		name string
		got  time.Time
		want time.Time
	}{
		{"done late Tue", choreNextDue(nil, nil, &monThu, day(16), day(17)), day(19)},
		{"done late Sat", choreNextDue(nil, nil, &monThu, day(19), day(21)), day(23)},
		{"done on time Thu", choreNextDue(nil, nil, &monThu, day(19), day(19)), day(23)},
		{"done on time Mon", choreNextDue(nil, nil, &monThu, day(16), day(16)), day(19)},
		{"done early Fri for Mon", choreNextDue(nil, nil, &monThu, day(23), day(20)), day(26)},
		{"first due on a ticked today", nextWeekday(day(19), monThu), day(19)},
		{"first due on Fri", nextWeekday(day(20), monThu), day(23)},
		{"every 3 days", choreNextDue(every(3), unit(g.ChoreUnitDay), nil, day(20), day(17)), day(20)},
		{"every 2 weeks", choreNextDue(every(2), unit(g.ChoreUnitWeek), nil, day(17), day(17)), time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)},
		{"every 2 months", choreNextDue(every(2), unit(g.ChoreUnitMonth), nil, day(17), day(19)), time.Date(2027, 1, 19, 0, 0, 0, 0, time.UTC)},
		{"monthly from the 31st", choreNextDue(every(1), unit(g.ChoreUnitMonth), nil, day(17), time.Date(2027, 1, 31, 0, 0, 0, 0, time.UTC)), time.Date(2027, 2, 28, 0, 0, 0, 0, time.UTC)},
	} {
		if !tc.got.Equal(tc.want) {
			t.Errorf(
				"%s: got %s, want %s",
				tc.name,
				tc.got.Format(time.DateOnly),
				tc.want.Format(time.DateOnly),
			)
		}
	}
	got := weekdaysOf(monThu | weekdayBit(time.Sunday))
	if !slices.Equal(got, []time.Weekday{time.Monday, time.Thursday, time.Sunday}) {
		t.Errorf("weekdaysOf: got %v", got)
	}
}

func TestChoreClean(t *testing.T) {
	t.Parallel()
	today := dateOf(time.Date(2026, 11, 19, 0, 0, 0, 0, time.UTC))
	a, b, stranger := uid(1), uid(2), uid(3)
	active := []dbqueries.ListActiveMembersRow{
		{
			UserID:    a,
			Username:  "a",
			AvatarKey: nil,
			Role:      g.RoleOwner,
			JoinedAt:  pgtype.Timestamptz{},
		},
		{
			UserID:    b,
			Username:  "b",
			AvatarKey: nil,
			Role:      g.RoleOwner,
			JoinedAt:  pgtype.Timestamptz{},
		},
	}
	ok := func() ChoreInput {
		return ChoreInput{
			Title:    " Bins ",
			Rotation: g.RotationFixed,
			Unit:     g.ChoreUnitWeek,
			Every:    2,
			Weekdays: nil,
			FirstDue: "2026-11-19",
			Members:  []pgtype.UUID{a, b},
			Assignee: b,
			Shown:    ChoreTurn{},
		}
	}
	f, err := ok().clean(today, pgtype.Date{}, active)
	if err != nil || f.title != "Bins" || *f.every != 2 || *f.unit != g.ChoreUnitWeek ||
		f.weekdays != nil ||
		!f.due.Equal(today.Time) {
		t.Fatalf("ok: got %+v %v", f, err)
	}
	in := ok()
	in.Unit, in.Weekdays = g.ChoreUnitWeekdays, []time.Weekday{time.Monday}
	if f, err := in.clean(
		today,
		pgtype.Date{},
		active,
	); err != nil || f.every != nil || *f.weekdays != 1 ||
		f.due.Format(time.DateOnly) != "2026-11-23" {
		t.Fatalf("weekdays: got %+v %v", f, err)
	}
	// the current due date may stay even when it is past
	in = ok()
	in.FirstDue = "2026-11-10"
	if _, err := in.clean(
		today,
		dateOf(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC)),
		active,
	); err != nil {
		t.Fatalf("current past due: %v", err)
	}
	for _, tc := range []struct {
		field string
		edit  func(*ChoreInput)
	}{
		{FieldChoreTitle, func(in *ChoreInput) { in.Title = "  " }},
		{FieldChoreTitle, func(in *ChoreInput) { in.Title = string(make([]rune, MaxChoreTitleLength+1)) + "x" }},
		{FieldChoreRotation, func(in *ChoreInput) { in.Rotation = "random" }},
		{FieldChoreSchedule, func(in *ChoreInput) { in.Unit = "year" }},
		{FieldChoreSchedule, func(in *ChoreInput) { in.Unit = g.ChoreUnitMonth; in.Every = 13 }},
		{FieldChoreSchedule, func(in *ChoreInput) { in.Every = 0 }},
		{FieldChoreSchedule, func(in *ChoreInput) { in.Every = 53 }},
		{FieldChoreSchedule, func(in *ChoreInput) { in.Unit = g.ChoreUnitDay; in.Every = 366 }},
		{FieldChoreSchedule, func(in *ChoreInput) { in.Unit = g.ChoreUnitWeekdays }},
		{FieldChoreFirstDue, func(in *ChoreInput) { in.FirstDue = "2026-11-18" }},
		{FieldChoreFirstDue, func(in *ChoreInput) { in.FirstDue = "tomorrow" }},
		{FieldChoreMembers, func(in *ChoreInput) { in.Members = nil }},
		{FieldChoreMembers, func(in *ChoreInput) { in.Members = []pgtype.UUID{a, a} }},
		{FieldChoreMembers, func(in *ChoreInput) { in.Members = []pgtype.UUID{a, stranger} }},
		{FieldChoreAssignee, func(in *ChoreInput) { in.Members = []pgtype.UUID{a} }},
	} {
		in := ok()
		tc.edit(&in)
		if _, err := in.clean(
			today,
			pgtype.Date{},
			active,
		); !errors.Is(
			err,
			FieldError{Field: tc.field},
		) {
			t.Errorf("%s: got %v", tc.field, err)
		}
	}
}

// choreTestHousehold is newTestHousehold with a third member
func choreTestHousehold(
	t *testing.T,
	s *DefaultService,
) (ownerM, memberM, thirdM, strangerM Membership) {
	t.Helper()
	ownerM, memberM, strangerM = newTestHousehold(t, s)
	overview, err := s.GetHouseholdOverview(t.Context(), ownerM)
	if err != nil {
		t.Fatal(err)
	}
	third := newTestUser(t, s)
	if _, err := s.JoinWithInvite(t.Context(), overview.Invites[0].Code, third); err != nil {
		t.Fatal(err)
	}
	return ownerM, memberM, mustMembership(t, s, ownerM.HouseholdID, third), strangerM
}

func everyDayChore(
	title, rotation string,
	assignee pgtype.UUID,
	members ...pgtype.UUID,
) ChoreInput {
	return ChoreInput{
		Title:    title,
		Rotation: rotation,
		Unit:     g.ChoreUnitWeekdays,
		Every:    0,
		Weekdays: []time.Weekday{
			time.Monday,
			time.Tuesday,
			time.Wednesday,
			time.Thursday,
			time.Friday,
			time.Saturday,
			time.Sunday,
		},
		FirstDue: "",
		Members:  members,
		Assignee: assignee,
		Shown:    ChoreTurn{},
	}
}

func mustCreateChore(t *testing.T, s *DefaultService, actor Membership, in ChoreInput) pgtype.UUID {
	t.Helper()
	id, err := s.CreateChore(t.Context(), actor, in)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func mustChore(t *testing.T, s *DefaultService, actor Membership, id pgtype.UUID) ChoreDetail {
	t.Helper()
	c, err := s.GetChore(t.Context(), actor, id)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// wantTurn checks whose turn chore id is and how many days from today it is due
func wantTurn(
	t *testing.T,
	s *DefaultService,
	actor Membership,
	id, assignee pgtype.UUID,
	inDays int,
	step string,
) Chore {
	t.Helper()
	c := mustChore(t, s, actor, id).Chore
	if c.AssigneeID != assignee || !c.NextDue.Equal(c.Today.AddDate(0, 0, inDays)) {
		t.Fatalf(
			"%s: got turn of %v due %s (today %s), want %v in %d days",
			step,
			c.AssigneeID,
			c.NextDue.Format(time.DateOnly),
			c.Today.Format(time.DateOnly),
			assignee,
			inDays,
		)
	}
	return c
}

func TestChoreFixedRotation(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, thirdM, strangerM := choreTestHousehold(t, s)
	id := mustCreateChore(
		t,
		s,
		ownerM,
		everyDayChore(
			"Bins",
			g.RotationFixed,
			pgtype.UUID{},
			ownerM.UserID,
			memberM.UserID,
			thirdM.UserID,
		),
	)
	c := wantTurn(t, s, ownerM, id, ownerM.UserID, 0, "created")

	// anyone can do it, the turn still moves on from whose it was
	turn := c.Turn()
	if _, _, err := s.DoneChore(ctx, memberM, id, turn, time.Time{}); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 1, "done")
	// a second click on the same turn does nothing
	wantErr(
		t,
		"done twice",
		doneErr(s.DoneChore(ctx, memberM, id, turn, time.Time{})),
		ErrChoreTurnMoved,
	)
	c = wantTurn(t, s, ownerM, id, memberM.UserID, 1, "done twice")

	if _, err := s.SkipChore(ctx, memberM, id, c.Turn()); err != nil {
		t.Fatal(err)
	}
	// skipped before its day, the next ticked day after it
	c = wantTurn(t, s, ownerM, id, thirdM.UserID, 2, "skipped")
	if _, err := s.PassChore(ctx, thirdM, id, c.Turn()); err != nil {
		t.Fatal(err)
	}
	// a pass keeps the date, a second one on the same page is still stale
	wantErr(t, "passed twice", logErr(s.PassChore(ctx, thirdM, id, c.Turn())), ErrChoreTurnMoved)
	wantTurn(t, s, ownerM, id, ownerM.UserID, 2, "passed")

	d := mustChore(t, s, ownerM, id)
	kinds := historyKinds(d.History)
	if !slices.Equal(kinds, []string{g.ChorePassed, g.ChoreSkipped, g.ChoreDone}) ||
		len(d.Chore.Members) != 3 ||
		d.Chore.Members[1].LastDone == nil ||
		d.Chore.Members[0].LastDone != nil {
		t.Fatalf("history: got %v, members %+v", kinds, d.Chore.Members)
	}
	wantKinds(t, s, ownerM, g.ActChoreAdded, g.ActChoreDone, g.ActChoreSkipped, g.ActChorePassed)

	// another household's chore is not found
	_, err := s.GetChore(ctx, strangerM, id)
	wantErr(t, "stranger get", err, g.ErrorNotFound)
	wantErr(
		t,
		"stranger done",
		doneErr(s.DoneChore(ctx, strangerM, id, c.Turn(), time.Time{})),
		g.ErrorNotFound,
	)
	wantErr(t, "stranger delete", s.DeleteChore(ctx, strangerM, id), g.ErrorNotFound)

	// the rota moves
	wantErr(
		t,
		"move stranger",
		s.MoveChoreMember(ctx, ownerM, id, strangerM.UserID, true),
		g.ErrorNotFound,
	)
	if err := s.MoveChoreMember(ctx, ownerM, id, memberM.UserID, true); err != nil {
		t.Fatal(err)
	}
	if err := s.MoveChoreMember(ctx, ownerM, id, memberM.UserID, true); err != nil {
		t.Fatal(err)
	}
	rota := rotaOf(mustChore(t, s, ownerM, id).Chore)
	if !slices.Equal(rota, []pgtype.UUID{memberM.UserID, ownerM.UserID, thirdM.UserID}) {
		t.Fatalf("moved: got %v", rota)
	}

	// an edit keeps the turn of someone still in the rota
	in := everyDayChore("Bins out", g.RotationFixed, pgtype.UUID{}, thirdM.UserID, ownerM.UserID)
	if err := s.UpdateChore(ctx, memberM, id, in); err != nil {
		t.Fatal(err)
	}
	if c := wantTurn(
		t,
		s,
		ownerM,
		id,
		ownerM.UserID,
		2,
		"edited",
	); c.Title != "Bins out" ||
		len(c.Members) != 2 {
		t.Fatalf("edited: got %+v", c)
	}
	in.Members = []pgtype.UUID{thirdM.UserID}
	if err := s.UpdateChore(ctx, memberM, id, in); err != nil {
		t.Fatal(err)
	}
	c = wantTurn(t, s, ownerM, id, thirdM.UserID, 2, "edited without the assignee")
	// a rota of one cannot pass
	wantErr(t, "pass alone", logErr(s.PassChore(ctx, thirdM, id, c.Turn())), g.ErrorInvalidInput)

	if err := s.DeleteChore(ctx, memberM, id); err != nil {
		t.Fatal(err)
	}
	wantKinds(t, s, ownerM, g.ActChoreDeleted)
}

// an edit form opened before a Done does not undo it when saved
func TestChoreStaleEdit(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, _, _ := choreTestHousehold(t, s)
	today, err := s.HouseholdToday(ctx, ownerM)
	if err != nil {
		t.Fatal(err)
	}
	in := everyDayChore("Bins", g.RotationFixed, ownerM.UserID, ownerM.UserID, memberM.UserID)
	in.Unit, in.Every, in.Weekdays = g.ChoreUnitWeek, 1, nil
	in.FirstDue = today.Format(time.DateOnly)
	id := mustCreateChore(t, s, ownerM, in)
	c := wantTurn(t, s, ownerM, id, ownerM.UserID, 0, "created")

	// the form as the edit page shows it
	in.FirstDue, in.Assignee, in.Shown = c.NextDue.Format(time.DateOnly), c.AssigneeID, c.Turn()
	if _, _, err := s.DoneChore(ctx, ownerM, id, c.Turn(), time.Time{}); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 7, "done")
	in.Title = "Bins out"
	if err := s.UpdateChore(ctx, memberM, id, in); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 7, "stale edit")

	// the stale form takes off whose turn it is now: its shown person gets the turn, no error about
	// someone it does not show
	in.Members = []pgtype.UUID{ownerM.UserID}
	if err := s.UpdateChore(ctx, ownerM, id, in); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, ownerM.UserID, 7, "stale edit without the turn's person")

	// a field changed on the form still changes
	in.Members = []pgtype.UUID{ownerM.UserID, memberM.UserID}
	c = mustChore(t, s, ownerM, id).Chore
	in.Shown = c.Turn()
	in.Assignee, in.FirstDue = memberM.UserID, c.Today.AddDate(0, 0, 3).Format(time.DateOnly)
	if err := s.UpdateChore(ctx, memberM, id, in); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 3, "changed")
}

func historyKinds(h []ChoreLogEntry) []string {
	var kinds []string
	for _, e := range h {
		kinds = append(kinds, e.Kind)
	}
	return kinds
}

func rotaOf(c Chore) []pgtype.UUID {
	var ids []pgtype.UUID
	for _, m := range c.Members {
		ids = append(ids, m.UserID)
	}
	return ids
}

func TestChoreLeastRecent(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, thirdM, _ := choreTestHousehold(t, s)
	id := mustCreateChore(
		t,
		s,
		ownerM,
		everyDayChore(
			"Dishes",
			g.RotationLeastRecent,
			pgtype.UUID{},
			ownerM.UserID,
			memberM.UserID,
			thirdM.UserID,
		),
	)
	step := func(f func(Membership, pgtype.UUID, ChoreTurn) error, actor Membership, want pgtype.UUID, name string) {
		t.Helper()
		c := mustChore(t, s, ownerM, id).Chore
		if err := f(actor, id, c.Turn()); err != nil {
			t.Fatal(err)
		}
		if got := mustChore(t, s, ownerM, id).Chore.AssigneeID; got != want {
			t.Fatalf("%s: got turn of %v, want %v", name, got, want)
		}
	}
	// a done on the turn's own day, an every-day chore done twice in a day would be an extra done
	done := func(a Membership, id pgtype.UUID, turn ChoreTurn) error {
		return doneErr(s.DoneChore(ctx, a, id, turn, turn.Due.Time))
	}
	skip := func(a Membership, id pgtype.UUID, turn ChoreTurn) error { return logErr(s.SkipChore(ctx, a, id, turn)) }
	wantTurn(t, s, ownerM, id, ownerM.UserID, 0, "created")
	step(done, ownerM, memberM.UserID, "owner done")
	// a skip is not done, the skipper stays first in line
	step(skip, memberM, memberM.UserID, "member skipped")
	step(done, memberM, thirdM.UserID, "member done")
	step(done, thirdM, ownerM.UserID, "third done")
	// the third does the owner's turn, the owner has done it longest ago
	step(done, thirdM, ownerM.UserID, "third did the owner's")
}

func TestChoreManual(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, _, strangerM := choreTestHousehold(t, s)
	id := mustCreateChore(
		t,
		s,
		ownerM,
		everyDayChore("Plants", g.RotationManual, memberM.UserID, ownerM.UserID, memberM.UserID),
	)
	c := wantTurn(t, s, ownerM, id, memberM.UserID, 0, "created")
	wantErr(t, "pass manual", logErr(s.PassChore(ctx, memberM, id, c.Turn())), g.ErrorInvalidInput)
	if _, _, err := s.DoneChore(ctx, memberM, id, c.Turn(), time.Time{}); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 1, "done stays")

	unassigned := mustCreateChore(
		t,
		s,
		ownerM,
		everyDayChore("Fridge", g.RotationManual, pgtype.UUID{}, ownerM.UserID),
	)
	wantTurn(t, s, ownerM, unassigned, pgtype.UUID{}, 0, "unassigned")
	wantErr(
		t,
		"assign stranger",
		s.AssignChore(ctx, ownerM, unassigned, strangerM.UserID),
		g.ErrorInvalidInput,
	)
	if err := s.AssignChore(ctx, memberM, unassigned, ownerM.UserID); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, unassigned, ownerM.UserID, 0, "assigned")
}

func TestChoreLeaver(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, thirdM, _ := choreTestHousehold(t, s)
	id := mustCreateChore(
		t,
		s,
		ownerM,
		everyDayChore(
			"Bins",
			g.RotationFixed,
			memberM.UserID,
			ownerM.UserID,
			memberM.UserID,
			thirdM.UserID,
		),
	)
	if err := s.Leave(ctx, memberM); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, id, thirdM.UserID, 0, "member left")
	if err := s.RemoveMember(ctx, ownerM, thirdM.UserID); err != nil {
		t.Fatal(err)
	}
	c := wantTurn(t, s, ownerM, id, ownerM.UserID, 0, "third removed")
	if got := rotaOf(c); !slices.Equal(got, []pgtype.UUID{ownerM.UserID}) {
		t.Fatalf("rota after leaving: got %v", got)
	}
	// a leaver cannot be put in a rota
	_, err := s.CreateChore(
		ctx,
		ownerM,
		everyDayChore("Floor", g.RotationFixed, pgtype.UUID{}, ownerM.UserID, memberM.UserID),
	)
	wantErr(t, "leaver in rota", err, FieldError{Field: FieldChoreMembers})
}

//nolint:paralleltest // touches every row
func TestNotifyChoresDue(t *testing.T) {
	s := newTestService(t)
	s.passPushDelay = 0
	locales.LoadLocales()
	ctx := t.Context()
	ownerM, memberM, _ := newTestHousehold(t, s)
	device := subscribeTestDevice(t, s, ownerM.UserID, "en")
	// the reminder hour 0 has always passed
	if err := s.UpdateHousehold(
		ctx,
		ownerM,
		"Flat",
		ownerM.Currency,
		"Europe/Tallinn",
		0,
	); err != nil {
		t.Fatal(err)
	}
	// other households' chores can be due too, count only this device
	notify := func(step string, want int) {
		t.Helper()
		if err := s.NotifyChoresDue(ctx); err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, p := range takePushes(s) {
			if p.endpoint == device {
				n++
			}
		}
		if n != want {
			t.Fatalf("%s: got %d pushes, want %d", step, n, want)
		}
	}
	id := mustCreateChore(
		t,
		s,
		memberM,
		everyDayChore("Bins", g.RotationFixed, ownerM.UserID, ownerM.UserID, memberM.UserID),
	)
	notify("due today", 1)
	notify("again", 0)

	// overdue and never pushed: one push, not a due push and a nudge
	c := mustChore(t, s, ownerM, id).Chore
	yesterday := dateOf(c.Today.AddDate(0, 0, -1))
	if err := s.db.SetChoreTurn(
		ctx,
		dbqueries.SetChoreTurnParams{
			NextDue:     yesterday,
			AssigneeID:  ownerM.UserID,
			Handed:      false,
			ID:          id,
			HouseholdID: ownerM.HouseholdID,
		},
	); err != nil {
		t.Fatal(err)
	}
	notify("overdue", 1)
	notify("overdue again", 0)

	// pushed on the day, nudged the day after
	if err := s.db.SetChoreTurn(
		ctx,
		dbqueries.SetChoreTurnParams{
			NextDue:     yesterday,
			AssigneeID:  ownerM.UserID,
			Handed:      false,
			ID:          id,
			HouseholdID: ownerM.HouseholdID,
		},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := s.db.ClaimChoreNotified(
		ctx,
		dbqueries.ClaimChoreNotifiedParams{
			Overdue:    false,
			ID:         id,
			NextDue:    yesterday,
			AssigneeID: ownerM.UserID,
		},
	); err != nil {
		t.Fatal(err)
	}
	notify("nudge", 1)
	notify("nudge again", 0)

	// a pass and an assignment push the new assignee, which stands for the due push and the nudge
	if err := s.AssignChore(ctx, ownerM, id, memberM.UserID); err != nil {
		t.Fatal(err)
	}
	takePushes(s)
	if _, err := s.PassChore(
		ctx,
		memberM,
		id,
		ChoreTurn{Due: yesterday, Assignee: memberM.UserID},
	); err != nil {
		t.Fatal(err)
	}
	pushes := takePushes(s)
	if len(pushes) != 1 || pushes[0].endpoint != device ||
		pushes[0].msg.Tag != "chore-"+id.String() {
		t.Fatalf("pass: got %v", pushes)
	}
	notify("after the pass", 0)
	// assigning whose turn it already is pushes nobody
	if err := s.AssignChore(ctx, memberM, id, ownerM.UserID); err != nil {
		t.Fatal(err)
	}
	notify("assigned again", 0)
}

// doneErr is the error of a DoneChore
func doneErr(_ pgtype.UUID, _ bool, err error) error { return err }

// logErr is the error of a SkipChore or PassChore
func logErr(_ pgtype.UUID, err error) error { return err }

// undoFixture is a fixed rota chore of owner, member and third due every day,
// and what the undo tests do to it
type undoFixture struct {
	t                    *testing.T
	s                    *DefaultService
	owner, member, third Membership
	id                   pgtype.UUID
}

func newUndoFixture(t *testing.T) undoFixture {
	s := newTestService(t)
	s.passPushDelay = 0
	locales.LoadLocales()
	owner, member, third, _ := choreTestHousehold(t, s)
	id := mustCreateChore(
		t,
		s,
		owner,
		everyDayChore(
			"Bins",
			g.RotationFixed,
			pgtype.UUID{},
			owner.UserID,
			member.UserID,
			third.UserID,
		),
	)
	return undoFixture{t: t, s: s, owner: owner, member: member, third: third, id: id}
}

func (f undoFixture) turn() ChoreTurn { return mustChore(f.t, f.s, f.owner, f.id).Chore.Turn() }

func (f undoFixture) done(a Membership) pgtype.UUID {
	f.t.Helper()
	logID, _, err := f.s.DoneChore(f.t.Context(), a, f.id, f.turn(), time.Time{})
	if err != nil {
		f.t.Fatal(err)
	}
	return logID
}

func (f undoFixture) skip(a Membership) pgtype.UUID {
	f.t.Helper()
	logID, err := f.s.SkipChore(f.t.Context(), a, f.id, f.turn())
	if err != nil {
		f.t.Fatal(err)
	}
	return logID
}

func (f undoFixture) pass(a Membership) pgtype.UUID {
	f.t.Helper()
	logID, err := f.s.PassChore(f.t.Context(), a, f.id, f.turn())
	if err != nil {
		f.t.Fatal(err)
	}
	return logID
}

func (f undoFixture) undo(a Membership, logID pgtype.UUID) error {
	return f.s.UndoChore(f.t.Context(), a, f.id, logID)
}

// stored is the chore's turn and reminders as the table has them
func (f undoFixture) stored() []any {
	c, err := f.s.db.LockChore(
		f.t.Context(),
		dbqueries.LockChoreParams{ID: f.id, HouseholdID: f.owner.HouseholdID},
	)
	if err != nil {
		f.t.Fatal(err)
	}
	return []any{c.NextDue, c.AssigneeID, c.NotifiedOn, c.NudgedOn}
}

func (f undoFixture) count(query string, args ...any) int {
	var n int
	if err := f.s.pool.QueryRow(f.t.Context(), query, args...).Scan(&n); err != nil {
		f.t.Fatal(err)
	}
	return n
}

func TestUndoDone(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	ctx := t.Context()
	today := dateOf(mustChore(t, f.s, f.owner, f.id).Chore.Today)
	// both reminders already sent
	if _, err := f.s.db.ClaimChoreNotified(
		ctx,
		dbqueries.ClaimChoreNotifiedParams{
			Overdue:    false,
			ID:         f.id,
			NextDue:    today,
			AssigneeID: f.owner.UserID,
		},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.db.ClaimChoreNudged(
		ctx,
		dbqueries.ClaimChoreNudgedParams{ID: f.id, NextDue: today, AssigneeID: f.owner.UserID},
	); err != nil {
		t.Fatal(err)
	}
	before := f.stored()
	logID := f.done(f.owner)
	wantErr(t, "done undone by another", f.undo(f.member, logID), ErrChoreTurnMoved)
	wantErr(t, "undo", f.undo(f.owner, logID), nil)
	if after := f.stored(); !reflect.DeepEqual(before, after) {
		t.Fatalf("turn: got %v, want %v", after, before)
	}
	if h := mustChore(t, f.s, f.owner, f.id).History; len(h) != 0 {
		t.Fatalf("history: got %+v", h)
	}
	if n := f.count(
		"SELECT count(*) FROM activity WHERE subject_id = $1 AND kind = $2",
		f.id,
		g.ActChoreDone,
	); n != 0 {
		t.Fatalf("activity rows: got %d", n)
	}
	wantErr(t, "undone twice", f.undo(f.owner, logID), ErrChoreTurnMoved)
}

func TestUndoSkipAndPass(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	before := f.stored()
	logID := f.skip(f.owner)
	wantErr(t, "skip undone by another", f.undo(f.member, logID), nil)
	if after := f.stored(); !reflect.DeepEqual(before, after) {
		t.Fatalf("turn after skip: got %v, want %v", after, before)
	}
	logID = f.pass(f.owner)
	wantErr(t, "pass undone by another", f.undo(f.member, logID), ErrChoreTurnMoved)
	wantErr(t, "pass undone", f.undo(f.owner, logID), nil)
	if after := f.stored(); !reflect.DeepEqual(before, after) {
		t.Fatalf("turn after pass: got %v, want %v", after, before)
	}
}

func TestUndoRefused(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	first := f.done(f.owner)
	second := f.done(f.member)
	wantErr(t, "older entry", f.undo(f.owner, first), ErrChoreTurnMoved)
	// stepping back: the newest goes, then the one before is the newest
	wantErr(t, "second", f.undo(f.member, second), nil)
	wantErr(t, "first", f.undo(f.owner, first), nil)

	third := f.done(f.owner)
	if err := f.s.AssignChore(t.Context(), f.owner, f.id, f.third.UserID); err != nil {
		t.Fatal(err)
	}
	wantErr(t, "turn moved by an assignment", f.undo(f.owner, third), ErrChoreTurnMoved)
}

func TestUndoGetChore(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	f.done(f.owner)
	f.skip(f.member)
	undoable := func(a Membership) []bool {
		var out []bool
		for _, e := range mustChore(t, f.s, a, f.id).History {
			out = append(out, e.Undoable)
		}
		return out
	}
	// only the newest entry, a skip by anyone
	if got := undoable(f.owner); !slices.Equal(got, []bool{true, false}) {
		t.Fatalf("owner: got %v", got)
	}
	f.done(f.third)
	if got, want := undoable(f.owner), []bool{false, false, false}; !slices.Equal(got, want) {
		t.Fatalf("owner after a done by the third: got %v", got)
	}
	if got := undoable(f.third); !slices.Equal(got, []bool{true, false, false}) {
		t.Fatalf("third: got %v", got)
	}
}

func TestUndoWeekdaysAndLeastRecent(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, thirdM, _ := choreTestHousehold(t, s)
	today, err := s.HouseholdToday(ctx, ownerM)
	if err != nil {
		t.Fatal(err)
	}
	earlier := today.AddDate(0, 0, -4)
	in := everyDayChore(
		"Dishes",
		g.RotationLeastRecent,
		ownerM.UserID,
		ownerM.UserID,
		memberM.UserID,
		thirdM.UserID,
	)
	in.Weekdays = []time.Weekday{today.AddDate(0, 0, 3).Weekday()}
	id := mustCreateChore(t, s, ownerM, in)
	lastDone := func() *time.Time {
		return mustChore(t, s, ownerM, id).Chore.Members[0].LastDone
	}

	// an extra done by the assignee hands the turn on, undo gives it back
	// and the done goes out of the rota's order
	c := wantTurn(t, s, ownerM, id, ownerM.UserID, 3, "created")
	logID, extra, err := s.DoneChore(ctx, ownerM, id, c.Turn(), earlier)
	if err != nil || !extra {
		t.Fatalf("extra done: got %v %v", extra, err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 3, "after the extra done")
	if lastDone() == nil {
		t.Fatal("the done is not in the rota")
	}
	wantErr(t, "undo extra", s.UndoChore(ctx, ownerM, id, logID), nil)
	wantTurn(t, s, ownerM, id, ownerM.UserID, 3, "after undo")
	if lastDone() != nil {
		t.Fatal("the undone done is still in the rota")
	}

	// a done for a later day than the due one: undo puts the due date back
	if err := s.db.SetChoreTurn(
		ctx,
		dbqueries.SetChoreTurnParams{
			NextDue:     dateOf(today.AddDate(0, 0, -10)),
			AssigneeID:  ownerM.UserID,
			Handed:      false,
			ID:          id,
			HouseholdID: ownerM.HouseholdID,
		},
	); err != nil {
		t.Fatal(err)
	}
	c = mustChore(t, s, ownerM, id).Chore
	logID, extra, err = s.DoneChore(ctx, ownerM, id, c.Turn(), earlier)
	if err != nil || extra {
		t.Fatalf("done for a later day: got %v %v", extra, err)
	}
	wantErr(t, "undo done for", s.UndoChore(ctx, ownerM, id, logID), nil)
	wantTurn(t, s, ownerM, id, ownerM.UserID, -10, "due date back")
}

func TestUndoPassPush(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	device := subscribeTestDevice(t, f.s, f.member.UserID, "en")

	// a pass is pushed after the delay, an undone pass younger than it never is
	f.pass(f.owner)
	wantPushes(t, "pass", takePushes(f.s), device)
	// the undo of an older pass tells the recipient
	wantErr(t, "undo old pass", f.undo(f.owner, mustLatestLog(t, f)), nil)
	got := takePushes(f.s)
	wantPushes(t, "taken back", got, device)
	if !strings.Contains(got[0].msg.Body, "took") {
		t.Fatalf("taken back body: %q", got[0].msg.Body)
	}

	f.s.passPushDelay = time.Hour
	logID := f.pass(f.owner)
	wantErr(t, "undo young pass", f.undo(f.owner, logID), nil)
	// stopping ends the wait, the pass is no longer the newest entry
	f.s.WaitPushes()
	wantPushes(t, "undone pass", takePushes(f.s))
}

func (f undoFixture) take(a Membership) pgtype.UUID {
	f.t.Helper()
	logID, err := f.s.TakeChore(f.t.Context(), a, f.id, f.turn())
	if err != nil {
		f.t.Fatal(err)
	}
	return logID
}

func TestTakeChore(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	ctx := t.Context()
	stale := f.turn()
	due := mustChore(t, f.s, f.owner, f.id).Chore.NextDue

	wantErr(t, "own turn", logErr(f.s.TakeChore(ctx, f.owner, f.id, stale)), g.ErrorInvalidInput)
	logID := f.take(f.member)
	c := mustChore(t, f.s, f.owner, f.id).Chore
	if c.AssigneeID != f.member.UserID || !c.NextDue.Equal(due) {
		t.Fatalf(
			"turn: got %v due %s, want the member's due %s",
			c.AssigneeID,
			c.NextDue.Format(time.DateOnly),
			due.Format(time.DateOnly),
		)
	}
	if n := f.count(
		"SELECT count(*) FROM chore_log WHERE id = $1 AND kind = $2 AND assignee_id = $3",
		logID,
		g.ChoreTaken,
		f.owner.UserID,
	); n != 1 {
		t.Fatalf("log rows of the take: got %d", n)
	}
	if n := f.count(
		"SELECT count(*) FROM activity WHERE subject_id = $1 AND kind = $2 AND target_user_id = $3",
		f.id,
		g.ActChoreTaken,
		f.owner.UserID,
	); n != 1 {
		t.Fatalf("activity rows: got %d", n)
	}
	// a take is not a done: nobody's last_done moves
	if m := c.Members; m[0].LastDone != nil || m[1].LastDone != nil {
		t.Fatalf("a take counted as done: %+v", m)
	}
	// the turn the page showed is gone
	wantErr(t, "stale turn", logErr(f.s.TakeChore(ctx, f.third, f.id, stale)), ErrChoreTurnMoved)

	// not in the rota
	other := mustCreateChore(
		t,
		f.s,
		f.owner,
		everyDayChore("Plants", g.RotationFixed, pgtype.UUID{}, f.owner.UserID, f.member.UserID),
	)
	turn := mustChore(t, f.s, f.owner, other).Chore.Turn()
	wantErr(
		t,
		"not in the rota",
		logErr(f.s.TakeChore(ctx, f.third, other, turn)),
		g.ErrorInvalidInput,
	)

	// nobody's turn
	if err := f.s.db.SetChoreTurn(
		ctx,
		dbqueries.SetChoreTurnParams{
			NextDue:     dateOf(due),
			AssigneeID:  pgtype.UUID{},
			Handed:      false,
			ID:          f.id,
			HouseholdID: f.owner.HouseholdID,
		},
	); err != nil {
		t.Fatal(err)
	}
	logID = f.take(f.third)
	if n := f.count(
		"SELECT count(*) FROM chore_log WHERE id = $1 AND assignee_id IS NULL",
		logID,
	); n != 1 {
		t.Fatalf("log row of the unassigned take: got %d", n)
	}
	wantErr(t, "undo unassigned take", f.undo(f.third, logID), nil)
	if c := mustChore(t, f.s, f.owner, f.id).Chore; c.AssigneeID.Valid {
		t.Fatalf("undo put %v back, want nobody", c.AssigneeID)
	}
}

func TestUndoTake(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	before := f.stored()
	logID := f.take(f.member)
	wantErr(t, "take undone by another", f.undo(f.owner, logID), ErrChoreTurnMoved)
	wantErr(t, "take undone", f.undo(f.member, logID), nil)
	if after := f.stored(); !reflect.DeepEqual(before, after) {
		t.Fatalf("turn after undo: got %v, want %v", after, before)
	}
	if n := f.count(
		"SELECT count(*) FROM activity WHERE subject_id = $1 AND kind = $2",
		f.id,
		g.ActChoreTaken,
	); n != 0 {
		t.Fatalf("activity rows: got %d", n)
	}
}

func TestTakePush(t *testing.T) {
	t.Parallel()
	f := newUndoFixture(t)
	device := subscribeTestDevice(t, f.s, f.owner.UserID, "en")

	// the previous assignee hears of a take after the delay, and of the undo of an older one
	f.take(f.member)
	got := takePushes(f.s)
	wantPushes(t, "take", got, device)
	if !strings.Contains(got[0].msg.Body, "took") {
		t.Fatalf("take body: %q", got[0].msg.Body)
	}
	wantErr(t, "undo old take", f.undo(f.member, mustLatestLog(t, f)), nil)
	got = takePushes(f.s)
	wantPushes(t, "given back", got, device)
	if !strings.Contains(got[0].msg.Body, "back to you") {
		t.Fatalf("given back body: %q", got[0].msg.Body)
	}

	// an undone take younger than the delay is never pushed
	f.s.passPushDelay = time.Hour
	logID := f.take(f.member)
	wantErr(t, "undo young take", f.undo(f.member, logID), nil)
	f.s.WaitPushes()
	wantPushes(t, "undone take", takePushes(f.s))
}

func mustLatestLog(t *testing.T, f undoFixture) pgtype.UUID {
	t.Helper()
	l, err := f.s.db.LatestChoreLog(
		t.Context(),
		dbqueries.LatestChoreLogParams{ChoreID: f.id, HouseholdID: f.owner.HouseholdID},
	)
	if err != nil {
		t.Fatal(err)
	}
	return l.ID
}

func TestChoreDoneDays(t *testing.T) {
	t.Parallel()
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) } // the 4th is a Friday
	fri := weekdayBit(time.Friday)
	thuMon := weekdayBit(time.Thursday) | weekdayBit(time.Monday)
	for _, tc := range []struct {
		name    string
		mask    int16
		nextDue time.Time
		today   time.Time
		days    []time.Time
		def     time.Time
	}{
		{"created on a Saturday", fri, day(11), day(5), []time.Time{day(4), day(11)}, day(4)},
		{"Thursday before the turn", fri, day(11), day(10), []time.Time{day(4), day(11)}, day(11)},
		{"missed turn", fri, day(4), day(10), []time.Time{day(4), day(11)}, day(11)},
		{"on a ticked day", fri, day(11), day(11), []time.Time{day(11)}, day(11)},
		{"a tie goes to the upcoming day", thuMon, day(14), day(12), []time.Time{day(10), day(14)}, day(14)},
	} {
		days, def := choreDoneDays(tc.mask, tc.nextDue, tc.today)
		if !slices.EqualFunc(days, tc.days, time.Time.Equal) || !def.Equal(tc.def) {
			t.Errorf(
				"%s: got %v default %s, want %v default %s",
				tc.name,
				days,
				def.Format(time.DateOnly),
				tc.days,
				tc.def.Format(time.DateOnly),
			)
		}
	}
	if days, def := (Chore{ID: pgtype.UUID{}, Title: "", Rotation: "", Unit: g.ChoreUnitWeek, Every: 1, Weekdays: nil, NextDue: time.Time{}, Today: time.Time{}, AssigneeID: pgtype.UUID{}, AssigneeName: "", Members: nil}).DoneDays(); days != nil ||
		!def.IsZero() {
		t.Errorf("not weekdays: got %v %v", days, def)
	}
}

func TestChoreRepeats(t *testing.T) {
	t.Parallel()
	day := func(m time.Month, d int) time.Time { return time.Date(2026, m, d, 0, 0, 0, 0, time.UTC) }
	dates := func(rs []choreRepeat) []time.Time {
		return utils.Map(rs, func(r choreRepeat) time.Time { return r.Date })
	}
	names := func(rs []choreRepeat) []string {
		return utils.Map(rs, func(r choreRepeat) string { return r.Assignee })
	}
	a, b, c := uid(1), uid(2), uid(3)
	rota := []ChoreMember{
		{UserID: a, Name: "A", LastDone: nil},
		{UserID: b, Name: "B", LastDone: nil},
		{UserID: c, Name: "C", LastDone: nil},
	}
	chore := func(unit string, every int, weekdays []time.Weekday, rotation string, nextDue time.Time) Chore {
		return Chore{
			ID:           pgtype.UUID{},
			Title:        "Bins",
			Rotation:     rotation,
			Unit:         unit,
			Every:        every,
			Weekdays:     weekdays,
			NextDue:      nextDue,
			Today:        day(12, 5),
			AssigneeID:   b,
			AssigneeName: "B",
			Members:      rota,
		}
	}
	same := func(name string, got, want []time.Time) {
		t.Helper()
		if !slices.EqualFunc(got, want, time.Time.Equal) {
			t.Errorf("%s: got %v, want %v", name, got, want)
		}
	}
	fridays := chore(
		g.ChoreUnitWeekdays,
		0,
		[]time.Weekday{time.Friday},
		g.RotationFixed,
		day(12, 11),
	)
	got := choreRepeats(fridays, day(12, 5), day(12, 31))
	same("fridays", dates(got), []time.Time{day(12, 18), day(12, 25)})
	// the names go on from the current turn and wrap, also for repeats before the window
	got = choreRepeats(fridays, day(12, 20), time.Date(2027, 1, 2, 0, 0, 0, 0, time.UTC))
	same(
		"fridays from the 20th",
		dates(got),
		[]time.Time{day(12, 25), time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)},
	)
	if want := []string{"A", "B"}; !slices.Equal(names(got), want) {
		t.Errorf("fixed names: got %v, want %v", names(got), want)
	}
	leastRecent := chore(
		g.ChoreUnitWeekdays, 0, []time.Weekday{time.Friday}, g.RotationLeastRecent, day(12, 11),
	)
	repeats := choreRepeats(leastRecent, day(12, 5), day(12, 20))
	if got := names(repeats); !slices.Equal(got, []string{""}) {
		t.Errorf("least recent has no names: got %q", got)
	}
	biweekly := chore(g.ChoreUnitWeek, 2, nil, g.RotationManual, day(12, 11))
	same(
		"every 2 weeks",
		dates(choreRepeats(biweekly, day(12, 5), day(12, 30))),
		[]time.Time{day(12, 25)},
	)
	// overdue: the first repeat counts from today, the next from that
	overdue := chore(g.ChoreUnitDay, 3, nil, g.RotationManual, day(12, 1))
	same(
		"overdue every 3 days",
		dates(choreRepeats(overdue, day(12, 5), day(12, 12))),
		[]time.Time{day(12, 8), day(12, 11)},
	)
	same("window ends first", dates(choreRepeats(fridays, day(12, 5), day(12, 11))), nil)
}

// a Done on a weekdays chore counts for the picked day: an earlier one only logs,
// a later one moves the turn
func TestChoreDoneFor(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, thirdM, _ := choreTestHousehold(t, s)
	today, err := s.HouseholdToday(ctx, ownerM)
	if err != nil {
		t.Fatal(err)
	}
	// ticks only the day in 3 days, so the days to pick from are 4 days ago and then
	in := everyDayChore("Bins", g.RotationFixed, ownerM.UserID, ownerM.UserID, memberM.UserID)
	in.Weekdays = []time.Weekday{today.AddDate(0, 0, 3).Weekday()}
	id := mustCreateChore(t, s, ownerM, in)
	c := wantTurn(t, s, ownerM, id, ownerM.UserID, 3, "created")
	earlier, upcoming := today.AddDate(0, 0, -4), today.AddDate(0, 0, 3)
	if days, _ := c.DoneDays(); !slices.EqualFunc(
		days,
		[]time.Time{earlier, upcoming},
		time.Time.Equal,
	) {
		t.Fatalf("days: got %v", days)
	}

	wantErr(
		t,
		"not a pick",
		doneErr(s.DoneChore(ctx, memberM, id, c.Turn(), today)),
		g.ErrorInvalidInput,
	)
	_, extra, err := s.DoneChore(ctx, memberM, id, c.Turn(), earlier)
	if err != nil || !extra {
		t.Fatalf("extra done: got %v %v", extra, err)
	}
	wantTurn(t, s, ownerM, id, ownerM.UserID, 3, "extra done keeps the turn")
	// the calendar has it on today, the day it was done, and not on tomorrow
	doneOn := func(day time.Time) int {
		t.Helper()
		items, err := s.ListCalendar(ctx, ownerM, day, day.AddDate(0, 0, 1))
		if err != nil {
			t.Fatal(err)
		}
		notDone := func(it CalendarItem) bool { return !it.Done || it.ID != id }
		return len(slices.DeleteFunc(items, notDone))
	}
	onToday, onTomorrow := doneOn(today), doneOn(today.AddDate(0, 0, 1))
	if onToday != 1 || onTomorrow != 0 {
		t.Fatalf("done on the calendar: %d today, %d tomorrow, want 1 and 0", onToday, onTomorrow)
	}
	// a least_recent turn moves off whoever just did it, the date stays
	in.Title, in.Rotation, in.Members = "Dishes", g.RotationLeastRecent, []pgtype.UUID{
		ownerM.UserID,
		memberM.UserID,
		thirdM.UserID,
	}
	lr := mustCreateChore(t, s, ownerM, in)
	lc := wantTurn(t, s, ownerM, lr, ownerM.UserID, 3, "least recent created")
	if _, _, err := s.DoneChore(ctx, ownerM, lr, lc.Turn(), earlier); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, lr, memberM.UserID, 3, "least recent extra done")
	// a turn handed on by hand stays when someone else does an extra, though the third never did it
	if err := s.AssignChore(ctx, ownerM, lr, ownerM.UserID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.DoneChore(
		ctx,
		memberM,
		lr,
		mustChore(t, s, ownerM, lr).Chore.Turn(),
		earlier,
	); err != nil {
		t.Fatal(err)
	}
	wantTurn(t, s, ownerM, lr, ownerM.UserID, 3, "extra done by another keeps an assigned turn")
	h := mustChore(t, s, ownerM, id).History
	// the member's extra on the owner's turn reads "did it", not "did it for" the owner
	if len(h) != 1 || h[0].Kind != g.ChoreDone || !h[0].Due.Equal(earlier) || h[0].ForOther {
		t.Fatalf("history: got %+v", h)
	}

	// a turn long overdue: a done for a later day than it moves the turn on from that day
	if err := s.db.SetChoreTurn(
		ctx,
		dbqueries.SetChoreTurnParams{
			NextDue:     dateOf(today.AddDate(0, 0, -10)),
			AssigneeID:  ownerM.UserID,
			Handed:      false,
			ID:          id,
			HouseholdID: ownerM.HouseholdID,
		},
	); err != nil {
		t.Fatal(err)
	}
	c = mustChore(t, s, ownerM, id).Chore
	_, extra, err = s.DoneChore(ctx, memberM, id, c.Turn(), earlier)
	if err != nil || extra {
		t.Fatalf("done for a later day: got %v %v", extra, err)
	}
	wantTurn(t, s, ownerM, id, memberM.UserID, 3, "done for a later day")
}
