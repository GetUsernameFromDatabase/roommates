package services

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/push"
	"roommates/internal/routes"
	"roommates/internal/utils"

	"github.com/jackc/pgx/v5/pgtype"
)

// ChoreInput is the chore form
type ChoreInput struct {
	Title    string
	Rotation string // g.Rotation*
	Unit     string // g.ChoreUnit*
	// with [g.ChoreEveryUnits]
	Every int
	// with [g.ChoreUnitWeekdays]
	Weekdays []time.Weekday
	// [time.DateOnly], the first due date of an Every chore,
	// a weekdays chore starts on the next ticked day
	FirstDue string
	// the rota, in order
	Members []pgtype.UUID
	// whose turn it is first, or the manual assignee, not valid for unassigned
	Assignee pgtype.UUID
	// the turn an edit form was shown with: FirstDue and Assignee still at it are no change, so a
	// Done, Skip or Pass made since stays, see [DefaultService.UpdateChore]
	Shown ChoreTurn
}

type ChoreMember struct {
	UserID pgtype.UUID
	Name   string
	// when they last did the chore, nil for never
	LastDone *time.Time
}

type Chore struct {
	ID       pgtype.UUID
	Title    string
	Rotation string
	Unit     string
	Every    int
	Weekdays []time.Weekday
	NextDue  time.Time
	// the household's local date, NextDue before it is overdue
	Today time.Time
	// not valid when it is nobody's turn
	AssigneeID   pgtype.UUID
	AssigneeName string
	// the rota, in order
	Members []ChoreMember
}

// ChoreTurn is the turn a page showed, Done, Skip and Pass act only while it is still the chore's:
// a second click or a stale page gets [ErrChoreTurnMoved]
type ChoreTurn struct {
	Due      pgtype.Date
	Assignee pgtype.UUID
}

// Turn is the chore's current turn
func (c Chore) Turn() ChoreTurn {
	return ChoreTurn{Due: dateOf(c.NextDue), Assignee: c.AssigneeID}
}

// ErrChoreTurnMoved is a Done, Skip or Pass on a turn that is no longer the chore's
var ErrChoreTurnMoved = errors.New("the chore's turn moved on")

type ChoreLogEntry struct {
	Kind         string // g.Chore{Done,Skipped,Passed,Taken}
	UserName     string
	AssigneeName string
	// someone did, skipped or passed another member's turn
	ForOther bool
	Due      time.Time
	// the household's local day it was done, skipped or passed
	On time.Time
	ID pgtype.UUID
	// whom a pass went to, empty when unknown (a pass from before undo, or an erased user)
	NextAssigneeName string
	// the viewer may undo it now, only ever set on the newest entry
	Undoable bool
}

// defaultPassPushDelay is how long a pass waits for an undo before its push goes out
const defaultPassPushDelay = 15 * time.Second

// choreLogTurn is what [choreUndoable] reads of a log row
type choreLogTurn struct {
	kind         string
	userID       pgtype.UUID
	prevAssignee pgtype.UUID
	nextDue      pgtype.Date
	nextAssignee pgtype.UUID
}

// choreUndoable says whether viewer may take back the newest log row e: a done or pass only by who
// made it, the row has its turns saved, the chore is still on the turn it left and the turn it
// came from has a rota member or nobody. rota is the chore's members.
func choreUndoable(viewer pgtype.UUID, e choreLogTurn, current ChoreTurn, rota []pgtype.UUID) bool {
	if e.kind != g.ChoreSkipped && e.userID != viewer {
		return false
	}
	return e.nextDue.Valid && current.Due.Valid && e.nextDue.Time.Equal(current.Due.Time) &&
		e.nextAssignee == current.Assignee && (!e.prevAssignee.Valid || slices.Contains(rota, e.prevAssignee))
}

type ChoreDetail struct {
	Chore Chore
	// the last [ChoreHistoryLength] entries, newest first
	History []ChoreLogEntry
}

// ChoreHistoryLength is how many log entries a chore's page shows
const ChoreHistoryLength = 5

// MaxChoreTitleLength is the longest chore title in runes
const MaxChoreTitleLength = 64

// what a [FieldError] of [DefaultService.CreateChore] and [DefaultService.UpdateChore] names
const (
	FieldChoreTitle    = "title"
	FieldChoreRotation = "rotation"
	FieldChoreSchedule = "schedule"
	FieldChoreFirstDue = "first_due"
	FieldChoreMembers  = "members"
	FieldChoreAssignee = "assignee"
)

// the longest Every of each unit, a year
var choreMaxEvery = map[string]int{g.ChoreUnitDay: 365, g.ChoreUnitWeek: 52, g.ChoreUnitMonth: 12}

var choreActivity = map[string]string{
	g.ChoreDone:    g.ActChoreDone,
	g.ChoreSkipped: g.ActChoreSkipped,
	g.ChorePassed:  g.ActChorePassed,
	g.ChoreTaken:   g.ActChoreTaken,
}

// weekdayBit is d's bit in a weekdays mask, Monday is bit 0
func weekdayBit(d time.Weekday) int16 {
	return 1 << ((int(d) + 6) % 7)
}

// weekdaysOf decodes a weekdays mask, Monday first
func weekdaysOf(mask int16) []time.Weekday {
	var days []time.Weekday
	for b := range 7 {
		if mask&(1<<b) != 0 {
			days = append(days, time.Weekday((b+1)%7))
		}
	}
	return days
}

// nextWeekday is the first day from from on, from itself included, that mask ticks
func nextWeekday(from time.Time, mask int16) time.Time {
	for i := range 7 {
		if d := from.AddDate(0, 0, i); mask&weekdayBit(d.Weekday()) != 0 {
			return d
		}
	}
	return from
}

// choreNextDue is when a chore due on due and done or skipped today is due again: its next ticked
// weekday after both (done early it still moves past due),
// or every days (weeks, months) from today, a month without today's day gives its last day
func choreNextDue(every *int16, unit *string, weekdays *int16, due, today time.Time) time.Time {
	if weekdays != nil {
		if due.After(today) {
			today = due
		}
		return nextWeekday(today.AddDate(0, 0, 1), *weekdays)
	}
	n := int(*every)
	switch *unit {
	case g.ChoreUnitMonth:
		return addIntervals(today, g.IntervalMonth, n)
	case g.ChoreUnitWeek:
		n *= 7
	}
	return today.AddDate(0, 0, n)
}

// weekdaysMask is the mask of days, see [weekdayBit]
func weekdaysMask(days []time.Weekday) int16 {
	var mask int16
	for _, d := range days {
		mask |= weekdayBit(d)
	}
	return mask
}

// choreDoneDays are the days a Done on a weekdays chore due on nextDue can count for,
// earliest first: nextDue, the ticked day on or before today and the one on or after it.
// def is the nearer of those
// two to today, the later on a tie.
func choreDoneDays(mask int16, nextDue, today time.Time) (days []time.Time, def time.Time) {
	prev := today
	for mask&weekdayBit(prev.Weekday()) == 0 {
		prev = prev.AddDate(0, 0, -1)
	}
	upcoming := nextWeekday(today, mask)
	def = upcoming
	if today.Sub(prev) < upcoming.Sub(today) {
		def = prev
	}
	days = []time.Time{nextDue, prev, upcoming}
	slices.SortFunc(days, time.Time.Compare)
	return slices.CompactFunc(days, time.Time.Equal), def
}

// DoneDays are the days a Done can count for and the one it does by default, see [choreDoneDays];
// nothing for a chore that is not on weekdays
func (c Chore) DoneDays() (days []time.Time, def time.Time) {
	if len(c.Weekdays) == 0 {
		return nil, time.Time{}
	}
	return choreDoneDays(weekdaysMask(c.Weekdays), c.NextDue, c.Today)
}

// choreFields is a checked [ChoreInput]
type choreFields struct {
	title    string
	every    *int16
	unit     *string
	weekdays *int16
	// the first due date, the next ticked weekday from today for a weekdays chore
	due time.Time
}

// clean checks in against the household's local date today and its active members;
// FirstDue may be before today when it is current, the chore's due date as it is
func (in ChoreInput) clean(
	today, current pgtype.Date,
	active []dbqueries.ListActiveMembersRow,
) (choreFields, error) {
	f := choreFields{title: "", every: nil, unit: nil, weekdays: nil, due: time.Time{}}
	var ok bool
	if f.title, ok = trimToLength(in.Title, 1, MaxChoreTitleLength); !ok {
		return f, FieldError{Field: FieldChoreTitle}
	}
	if !slices.Contains(g.Rotations, in.Rotation) {
		return f, FieldError{Field: FieldChoreRotation}
	}
	switch in.Unit {
	case g.ChoreUnitWeekdays:
		var mask int16
		for _, d := range in.Weekdays {
			if d < time.Sunday || d > time.Saturday {
				return f, FieldError{Field: FieldChoreSchedule}
			}
			mask |= weekdayBit(d)
		}
		if mask == 0 {
			return f, FieldError{Field: FieldChoreSchedule}
		}
		f.weekdays, f.due = &mask, nextWeekday(today.Time, mask)
	case g.ChoreUnitDay, g.ChoreUnitWeek, g.ChoreUnitMonth:
		if in.Every < 1 || in.Every > choreMaxEvery[in.Unit] {
			return f, FieldError{Field: FieldChoreSchedule}
		}
		//nolint:gosec // in.Every is checked against choreMaxEvery above
		every, unit := int16(in.Every), in.Unit
		f.every, f.unit = &every, &unit
		d, err := time.Parse(time.DateOnly, strings.TrimSpace(in.FirstDue))
		isCurrent := current.Valid && d.Equal(current.Time)
		if err != nil || (d.Before(today.Time) && !isCurrent) {
			return f, FieldError{Field: FieldChoreFirstDue}
		}
		f.due = d
	default:
		return f, FieldError{Field: FieldChoreSchedule}
	}
	if len(in.Members) == 0 {
		return f, FieldError{Field: FieldChoreMembers}
	}
	for i, m := range in.Members {
		if slices.Contains(in.Members[:i], m) ||
			!slices.ContainsFunc(
				active,
				func(a dbqueries.ListActiveMembersRow) bool { return a.UserID == m },
			) {
			return f, FieldError{Field: FieldChoreMembers}
		}
	}
	if in.Assignee.Valid && !slices.Contains(in.Members, in.Assignee) {
		return f, FieldError{Field: FieldChoreAssignee}
	}
	return f, nil
}

// cleanChore checks in under the household lock a leaver takes, see [DefaultService.Leave]
func cleanChore(
	ctx context.Context,
	q *dbqueries.Queries,
	actor Membership,
	in ChoreInput,
	current pgtype.Date,
) (choreFields, error) {
	if err := q.LockHousehold(ctx, actor.HouseholdID); err != nil {
		return choreFields{}, err
	}
	today, err := q.HouseholdToday(ctx, actor.HouseholdID)
	if err != nil {
		return choreFields{}, err
	}
	active, err := q.ListActiveMembers(ctx, actor.HouseholdID)
	if err != nil {
		return choreFields{}, err
	}
	return in.clean(today, current, active)
}

// setChoreRota replaces the rota of chore id with members in order
func setChoreRota(
	ctx context.Context,
	q *dbqueries.Queries,
	actor Membership,
	id pgtype.UUID,
	members []pgtype.UUID,
) error {
	if err := q.DeleteChoreMembers(
		ctx,
		dbqueries.DeleteChoreMembersParams{ChoreID: id, HouseholdID: actor.HouseholdID},
	); err != nil {
		return err
	}
	for i, m := range members {
		if err := q.InsertChoreMember(
			ctx,
			dbqueries.InsertChoreMemberParams{
				ChoreID:     id,
				HouseholdID: actor.HouseholdID,
				UserID:      m,
				Position:    int32(i),
			},
		); err != nil {
			return err
		}
	}
	return nil
}

// firstAssignee is assignee, or when it is not valid whose turn the rota rule gives first
// (nobody for a manual chore)
func firstAssignee(
	ctx context.Context,
	q *dbqueries.Queries,
	id, assignee pgtype.UUID,
) (pgtype.UUID, error) {
	if assignee.Valid {
		return assignee, nil
	}
	return q.ChoreNextAssignee(
		ctx,
		dbqueries.ChoreNextAssigneeParams{ChoreID: id, After: pgtype.UUID{}, ExcludeAfter: false},
	)
}

// lockChore locks the actor's chore id, [g.ErrorNotFound] for another household's
func lockChore(
	ctx context.Context,
	q *dbqueries.Queries,
	actor Membership,
	id pgtype.UUID,
) (dbqueries.Chore, error) {
	c, err := q.LockChore(ctx, dbqueries.LockChoreParams{ID: id, HouseholdID: actor.HouseholdID})
	return c, noRowsAs(err, g.ErrorNotFound)
}

// HouseholdToday is the household's local date, the server's clock may be in another zone
func (s *DefaultService) HouseholdToday(ctx context.Context, actor Membership) (time.Time, error) {
	d, err := s.db.HouseholdToday(ctx, actor.HouseholdID)
	return d.Time, err
}

// ListChores returns the household's chores, soonest due first
func (s *DefaultService) ListChores(ctx context.Context, actor Membership) ([]Chore, error) {
	return s.listChores(ctx, actor, pgtype.UUID{})
}

func (s *DefaultService) listChores(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
) ([]Chore, error) {
	rows, err := s.db.ListChores(
		ctx,
		dbqueries.ListChoresParams{HouseholdID: actor.HouseholdID, ID: id},
	)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	members, err := s.db.ListChoreMembers(
		ctx,
		dbqueries.ListChoreMembersParams{HouseholdID: actor.HouseholdID, ChoreID: id},
	)
	if err != nil {
		return nil, err
	}
	rotas := map[pgtype.UUID][]ChoreMember{}
	for _, m := range members {
		var last *time.Time
		if m.LastDone.Valid {
			last = &m.LastDone.Time
		}
		rotas[m.ChoreID] = append(
			rotas[m.ChoreID],
			ChoreMember{UserID: m.UserID, Name: m.Username, LastDone: last},
		)
	}
	return utils.Map(rows, func(r dbqueries.ListChoresRow) Chore {
		c := Chore{
			ID:           r.ID,
			Title:        r.Title,
			Rotation:     r.Rotation,
			Unit:         g.ChoreUnitWeekdays,
			Every:        0,
			Weekdays:     nil,
			NextDue:      r.NextDue.Time,
			Today:        r.Today.Time,
			AssigneeID:   r.AssigneeID,
			AssigneeName: r.AssigneeName,
			Members:      rotas[r.ID],
		}
		if r.Weekdays != nil {
			c.Weekdays = weekdaysOf(*r.Weekdays)
		} else {
			c.Unit, c.Every = *r.EveryUnit, int(*r.Every)
		}
		return c
	}), nil
}

// GetChore returns [g.ErrorNotFound] if the chore is not in the actor's household
func (s *DefaultService) GetChore(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
) (ChoreDetail, error) {
	if !id.Valid {
		return ChoreDetail{}, g.ErrorNotFound
	}
	chores, err := s.listChores(ctx, actor, id)
	if err != nil {
		return ChoreDetail{}, err
	}
	if len(chores) == 0 {
		return ChoreDetail{}, g.ErrorNotFound
	}
	log, err := s.db.ListChoreLog(
		ctx,
		dbqueries.ListChoreLogParams{
			ChoreID:     id,
			HouseholdID: actor.HouseholdID,
			Lim:         ChoreHistoryLength,
		},
	)
	detail := ChoreDetail{
		Chore: chores[0],
		History: utils.Map(log, func(l dbqueries.ListChoreLogRow) ChoreLogEntry {
			return ChoreLogEntry{
				Kind:             l.Kind,
				UserName:         l.UserName,
				AssigneeName:     l.AssigneeName,
				ForOther:         l.ForOther,
				Due:              l.Due.Time,
				On:               l.DoneOn.Time,
				ID:               l.ID,
				NextAssigneeName: l.NextAssigneeName,
				Undoable:         false,
			}
		}),
	}
	if err == nil && len(log) > 0 {
		rota := utils.Map(detail.Chore.Members, func(m ChoreMember) pgtype.UUID { return m.UserID })
		l := log[0]
		detail.History[0].Undoable = choreUndoable(
			actor.UserID,
			choreLogTurn{
				kind:         l.Kind,
				userID:       l.UserID,
				prevAssignee: l.PrevAssigneeID,
				nextDue:      l.NextDue,
				nextAssignee: l.NextAssigneeID,
			},
			detail.Chore.Turn(),
			rota,
		)
	}
	return detail, err
}

// CreateChore returns a [FieldError] for a bad field
func (s *DefaultService) CreateChore(
	ctx context.Context,
	actor Membership,
	in ChoreInput,
) (pgtype.UUID, error) {
	var id pgtype.UUID
	err := s.inTx(ctx, func(q *dbqueries.Queries) error {
		f, err := cleanChore(ctx, q, actor, in, pgtype.Date{})
		if err != nil {
			return err
		}
		if id, err = q.InsertChore(ctx, dbqueries.InsertChoreParams{
			HouseholdID: actor.HouseholdID,
			Title:       f.title,
			Rotation:    in.Rotation,
			Every:       f.every,
			EveryUnit:   f.unit,
			Weekdays:    f.weekdays,
			NextDue:     dateOf(f.due),
			CreatedBy:   actor.UserID,
		}); err != nil {
			return err
		}
		if err := setChoreRota(ctx, q, actor, id, in.Members); err != nil {
			return err
		}
		assignee, err := firstAssignee(ctx, q, id, in.Assignee)
		if err != nil {
			return err
		}
		if err := q.SetChoreTurn(
			ctx,
			dbqueries.SetChoreTurnParams{
				NextDue:     dateOf(f.due),
				AssigneeID:  assignee,
				Handed:      false,
				ID:          id,
				HouseholdID: actor.HouseholdID,
			},
		); err != nil {
			return err
		}
		return logActivity(
			ctx,
			q,
			actor,
			ActivityEntry{
				Kind:         g.ActChoreAdded,
				SubjectID:    id,
				TargetUserID: pgtype.UUID{},
				Title:        f.title,
				AmountCents:  nil,
				Currency:     "",
			},
		)
	})
	return id, err
}

// UpdateChore returns a [FieldError] for a bad field,
// [g.ErrorNotFound] for another household's chore
func (s *DefaultService) UpdateChore(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
	in ChoreInput,
) error {
	return s.inTx(ctx, func(q *dbqueries.Queries) error {
		// the household is locked before the chore like a leaver does, see [cleanChore]
		if err := q.LockHousehold(ctx, actor.HouseholdID); err != nil {
			return err
		}
		c, err := lockChore(ctx, q, actor, id)
		if err != nil {
			return err
		}
		// a field the form still has as it was shown takes the chore's current turn,
		// the person only while the posted rota keeps them,
		// else the error would name someone the form does not show
		if in.Shown.Due.Valid {
			if in.FirstDue == in.Shown.Due.Time.Format(time.DateOnly) {
				in.FirstDue = c.NextDue.Time.Format(time.DateOnly)
			}
			if in.Assignee == in.Shown.Assignee &&
				(!c.AssigneeID.Valid || slices.Contains(in.Members, c.AssigneeID)) {
				in.Assignee = c.AssigneeID
			}
		}
		f, err := cleanChore(ctx, q, actor, in, c.NextDue)
		if err != nil {
			return err
		}
		// a weekdays chore keeps its turn's date unless its days changed
		if f.weekdays != nil && c.Weekdays != nil && *f.weekdays == *c.Weekdays {
			f.due = c.NextDue.Time
		}
		if err := q.UpdateChore(ctx, dbqueries.UpdateChoreParams{
			Title:       f.title,
			Rotation:    in.Rotation,
			Every:       f.every,
			EveryUnit:   f.unit,
			Weekdays:    f.weekdays,
			NextDue:     dateOf(f.due),
			ID:          id,
			HouseholdID: actor.HouseholdID,
		}); err != nil {
			return err
		}
		if err := setChoreRota(ctx, q, actor, id, in.Members); err != nil {
			return err
		}
		assignee := in.Assignee
		if !assignee.Valid && slices.Contains(in.Members, c.AssigneeID) {
			assignee = c.AssigneeID
		}
		if assignee, err = firstAssignee(
			ctx,
			q,
			id,
			assignee,
		); err != nil ||
			assignee == c.AssigneeID {
			return err
		}
		return q.SetChoreTurn(
			ctx,
			dbqueries.SetChoreTurnParams{
				NextDue:     dateOf(f.due),
				AssigneeID:  assignee,
				Handed:      false,
				ID:          id,
				HouseholdID: actor.HouseholdID,
			},
		)
	})
}

func (s *DefaultService) DeleteChore(ctx context.Context, actor Membership, id pgtype.UUID) error {
	return s.inTx(ctx, func(q *dbqueries.Queries) error {
		// the household is locked before the chore like a leaver does, see [cleanChore]
		if err := q.LockHousehold(ctx, actor.HouseholdID); err != nil {
			return err
		}
		c, err := lockChore(ctx, q, actor, id)
		if err != nil {
			return err
		}
		params := dbqueries.DeleteChoreParams{ID: id, HouseholdID: actor.HouseholdID}
		if err := rowsAffected(q.DeleteChore(ctx, params)); err != nil {
			return err
		}
		return logActivity(
			ctx,
			q,
			actor,
			ActivityEntry{
				Kind:         g.ActChoreDeleted,
				SubjectID:    id,
				TargetUserID: pgtype.UUID{},
				Title:        c.Title,
				AmountCents:  nil,
				Currency:     "",
			},
		)
	})
}

// DoneChore marks turn done by the actor. A weekdays chore counts it for the day for, one of
// [Chore.DoneDays] (zero for its default),
// [g.ErrorInvalidInput] for any other. extra is a done for a day before the turn's:
// it is logged and the turn's date stays, a least_recent assignee who did it
// hands it to whoever did it longest ago.
//
// logID is the new log entry, what [DefaultService.UndoChore] takes.
func (s *DefaultService) DoneChore(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
	turn ChoreTurn,
	doneFor time.Time,
) (logID pgtype.UUID, extra bool, err error) {
	return s.moveChoreTurn(ctx, actor, id, turn, g.ChoreDone, doneFor)
}

// SkipChore drops turn's due date
func (s *DefaultService) SkipChore(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
	turn ChoreTurn,
) (pgtype.UUID, error) {
	logID, _, err := s.moveChoreTurn(ctx, actor, id, turn, g.ChoreSkipped, time.Time{})
	return logID, err
}

// PassChore hands turn on with the same due date,
// [g.ErrorInvalidInput] for a manual chore or a rota of one
func (s *DefaultService) PassChore(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
	turn ChoreTurn,
) (pgtype.UUID, error) {
	logID, _, err := s.moveChoreTurn(ctx, actor, id, turn, g.ChorePassed, time.Time{})
	return logID, err
}

// TakeChore makes turn the actor's with the same due date, [g.ErrorInvalidInput] when the actor is
// not in the rota or it is already their turn
func (s *DefaultService) TakeChore(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
	turn ChoreTurn,
) (pgtype.UUID, error) {
	logID, _, err := s.moveChoreTurn(ctx, actor, id, turn, g.ChoreTaken, time.Time{})
	return logID, err
}

// moveChoreTurn logs kind (a g.Chore* value) for turn and hands the turn on, a pass or take
// with the same date, a done or skip with the next one;
// [ErrChoreTurnMoved] when turn is not current.
// doneFor is only for a done of a weekdays chore, see [DefaultService.DoneChore].
func (s *DefaultService) moveChoreTurn(
	ctx context.Context,
	actor Membership,
	id pgtype.UUID,
	turn ChoreTurn,
	kind string,
	doneFor time.Time,
) (logID pgtype.UUID, extra bool, _ error) {
	pass, take := kind == g.ChorePassed, kind == g.ChoreTaken
	sameDay := pass || take
	var c dbqueries.Chore
	var next pgtype.UUID
	err := s.inTx(ctx, func(q *dbqueries.Queries) error {
		// the rota is read under the lock a leaver takes, see [DefaultService.Leave]
		if err := q.LockHousehold(ctx, actor.HouseholdID); err != nil {
			return err
		}
		var err error
		if c, err = lockChore(ctx, q, actor, id); err != nil {
			return err
		}
		// a second click or a stale page;
		// a pass or take keeps the date, so the assignee tells it too
		if !turn.Due.Valid || !c.NextDue.Time.Equal(turn.Due.Time) ||
			c.AssigneeID != turn.Assignee {
			return ErrChoreTurnMoved
		}
		if pass && c.Rotation == g.RotationManual {
			return g.ErrorInvalidInput
		}
		if take {
			rota, err := q.ListChoreMembers(
				ctx,
				dbqueries.ListChoreMembersParams{HouseholdID: actor.HouseholdID, ChoreID: id},
			)
			if err != nil {
				return err
			}
			if c.AssigneeID == actor.UserID ||
				!slices.ContainsFunc(
					rota,
					func(m dbqueries.ListChoreMembersRow) bool { return m.UserID == actor.UserID },
				) {
				return g.ErrorInvalidInput
			}
		}
		nextDue, due := c.NextDue, c.NextDue
		if !sameDay {
			today, err := q.HouseholdToday(ctx, actor.HouseholdID)
			if err != nil {
				return err
			}
			following := choreNextDue(c.Every, c.EveryUnit, c.Weekdays, c.NextDue.Time, today.Time)
			nextDue = dateOf(following)
			if kind == g.ChoreDone && c.Weekdays != nil {
				days, def := choreDoneDays(*c.Weekdays, c.NextDue.Time, today.Time)
				if doneFor.IsZero() {
					doneFor = def
				} else if !slices.ContainsFunc(days, doneFor.Equal) {
					return g.ErrorInvalidInput
				}
				due = dateOf(doneFor)
				extra = doneFor.Before(c.NextDue.Time)
				nextDue = dateOf(nextWeekday(doneFor.AddDate(0, 0, 1), *c.Weekdays))
			}
		}
		// an extra done was done for nobody's turn, its history line is not "did it for <assignee>"
		logAssignee := c.AssigneeID
		if extra {
			logAssignee = actor.UserID
		}
		// logged first, a least_recent rota goes by the done rows
		if logID, err = q.InsertChoreLog(ctx, dbqueries.InsertChoreLogParams{
			ChoreID:        id,
			HouseholdID:    actor.HouseholdID,
			Kind:           kind,
			UserID:         actor.UserID,
			AssigneeID:     logAssignee,
			Due:            due,
			PrevDue:        c.NextDue,
			PrevAssigneeID: c.AssigneeID,
			PrevNotifiedOn: c.NotifiedOn,
			PrevNudgedOn:   c.NudgedOn,
		}); err != nil {
			return err
		}
		if extra {
			// an earlier day than the turn's: the turn's date and reminders stay;
			// a least_recent assignee who did it is no longer least recent,
			// a turn passed or assigned to someone else stays theirs
			left := c.AssigneeID
			if c.Rotation == g.RotationLeastRecent && actor.UserID == c.AssigneeID {
				if next, err = q.ChoreNextAssignee(
					ctx,
					dbqueries.ChoreNextAssigneeParams{
						ChoreID:      id,
						After:        c.AssigneeID,
						ExcludeAfter: false,
					},
				); err != nil {
					return err
				}
				if next != c.AssigneeID {
					if err := q.SetChoreTurn(
						ctx,
						dbqueries.SetChoreTurnParams{
							NextDue:     c.NextDue,
							AssigneeID:  next,
							Handed:      false,
							ID:          id,
							HouseholdID: actor.HouseholdID,
						},
					); err != nil {
						return err
					}
					left = next
				}
			}
			if err := q.SetChoreLogNext(
				ctx,
				dbqueries.SetChoreLogNextParams{
					NextDue:        c.NextDue,
					NextAssigneeID: left,
					ID:             logID,
					HouseholdID:    actor.HouseholdID,
				},
			); err != nil {
				return err
			}
			return logActivity(
				ctx,
				q,
				actor,
				ActivityEntry{
					Kind:         choreActivity[kind],
					SubjectID:    id,
					TargetUserID: logAssignee,
					Title:        c.Title,
					AmountCents:  nil,
					Currency:     "",
				},
			)
		}
		if take {
			next = actor.UserID
		} else if next, err = q.ChoreNextAssignee(ctx, dbqueries.ChoreNextAssigneeParams{ChoreID: id, After: c.AssigneeID, ExcludeAfter: pass}); err != nil {
			return err
		}
		if pass && !next.Valid {
			return g.ErrorInvalidInput
		}
		if err := q.SetChoreTurn(
			ctx,
			dbqueries.SetChoreTurnParams{
				NextDue:     nextDue,
				AssigneeID:  next,
				Handed:      sameDay,
				ID:          id,
				HouseholdID: actor.HouseholdID,
			},
		); err != nil {
			return err
		}
		if err := q.SetChoreLogNext(
			ctx,
			dbqueries.SetChoreLogNextParams{
				NextDue:        nextDue,
				NextAssigneeID: next,
				ID:             logID,
				HouseholdID:    actor.HouseholdID,
			},
		); err != nil {
			return err
		}
		target := c.AssigneeID
		if pass {
			target = next
		}
		return logActivity(
			ctx,
			q,
			actor,
			ActivityEntry{
				Kind:         choreActivity[kind],
				SubjectID:    id,
				TargetUserID: target,
				Title:        c.Title,
				AmountCents:  nil,
				Currency:     "",
			},
		)
	})
	if err != nil {
		return pgtype.UUID{}, false, err
	}
	if pass {
		s.pushTurnMove(ctx, actor, c, next, logID, locales.LK_ChorePushPassedBody)
	} else if take {
		s.pushTurnMove(ctx, actor, c, c.AssigneeID, logID, locales.LK_ChorePushTakenBody)
	}
	return logID, extra, nil
}

// pushTurnMove pushes the pass or take logID to its recipient to after passPushDelay,
// or when the server stops, but only if it is still the chore's newest entry:
// an undone one was never news
func (s *DefaultService) pushTurnMove(
	ctx context.Context,
	actor Membership,
	c dbqueries.Chore,
	to, logID pgtype.UUID,
	body locales.LK,
) {
	ctx = context.WithoutCancel(ctx)
	s.pushing.Go(func() {
		select {
		case <-time.After(s.passPushDelay):
		case <-s.stopping:
		}
		latest, err := s.db.LatestChoreLog(
			ctx,
			dbqueries.LatestChoreLogParams{ChoreID: c.ID, HouseholdID: c.HouseholdID},
		)
		if err != nil || latest.ID != logID {
			return
		}
		s.pushChoreTurn(ctx, actor, c, to, body)
	})
}

// UndoChore takes back the chore's newest log entry logID, putting its turn back as it was and
// removing the entry and its activity. [ErrChoreTurnMoved] when it is not the newest, the actor may
// not undo it (see [choreUndoable]) or the chore moved on since.
func (s *DefaultService) UndoChore(
	ctx context.Context,
	actor Membership,
	id, logID pgtype.UUID,
) error {
	var c dbqueries.Chore
	var entry dbqueries.ChoreLog
	err := s.inTx(ctx, func(q *dbqueries.Queries) error {
		// locked in the order moveChoreTurn does
		if err := q.LockHousehold(ctx, actor.HouseholdID); err != nil {
			return err
		}
		var err error
		if c, err = lockChore(ctx, q, actor, id); err != nil {
			return err
		}
		if entry, err = q.LatestChoreLog(
			ctx,
			dbqueries.LatestChoreLogParams{ChoreID: id, HouseholdID: actor.HouseholdID},
		); err != nil {
			return noRowsAs(err, ErrChoreTurnMoved)
		}
		rota, err := q.ListChoreMembers(
			ctx,
			dbqueries.ListChoreMembersParams{HouseholdID: actor.HouseholdID, ChoreID: id},
		)
		if err != nil {
			return err
		}
		members := utils.Map(
			rota,
			func(m dbqueries.ListChoreMembersRow) pgtype.UUID { return m.UserID },
		)
		turn := choreLogTurn{
			kind:         entry.Kind,
			userID:       entry.UserID,
			prevAssignee: entry.PrevAssigneeID,
			nextDue:      entry.NextDue,
			nextAssignee: entry.NextAssigneeID,
		}
		if entry.ID != logID ||
			!choreUndoable(
				actor.UserID,
				turn,
				ChoreTurn{Due: c.NextDue, Assignee: c.AssigneeID},
				members,
			) {
			return ErrChoreTurnMoved
		}
		if err := q.DeleteChoreLog(
			ctx,
			dbqueries.DeleteChoreLogParams{ID: logID, HouseholdID: actor.HouseholdID},
		); err != nil {
			return err
		}
		if err := q.RestoreChoreTurn(
			ctx,
			dbqueries.RestoreChoreTurnParams{
				NextDue:     entry.PrevDue,
				AssigneeID:  entry.PrevAssigneeID,
				NotifiedOn:  entry.PrevNotifiedOn,
				NudgedOn:    entry.PrevNudgedOn,
				ID:          id,
				HouseholdID: actor.HouseholdID,
			},
		); err != nil {
			return err
		}
		return q.DeleteChoreActivity(
			ctx,
			dbqueries.DeleteChoreActivityParams{
				HouseholdID: actor.HouseholdID,
				SubjectID:   id,
				ActorID:     entry.UserID,
				Kind:        choreActivity[entry.Kind],
				CreatedAt:   entry.CreatedAt,
			},
		)
	})
	// a younger pass or take was not pushed yet, see pushTurnMove
	if err == nil && time.Since(entry.CreatedAt.Time) > s.passPushDelay {
		switch entry.Kind {
		case g.ChorePassed:
			s.pushChoreTurn(ctx, actor, c, entry.NextAssigneeID, locales.LK_ChorePushTakenBackBody)
		case g.ChoreTaken:
			s.pushChoreTurn(ctx, actor, c, entry.PrevAssigneeID, locales.LK_ChorePushGivenBackBody)
		}
	}
	return err
}

// AssignChore gives the turn to userID, who must be in the rota
func (s *DefaultService) AssignChore(
	ctx context.Context,
	actor Membership,
	id, userID pgtype.UUID,
) error {
	var c dbqueries.Chore
	err := s.inTx(ctx, func(q *dbqueries.Queries) error {
		if err := q.LockHousehold(ctx, actor.HouseholdID); err != nil {
			return err
		}
		var err error
		if c, err = lockChore(ctx, q, actor, id); err != nil {
			return err
		}
		rota, err := q.ListChoreMembers(
			ctx,
			dbqueries.ListChoreMembersParams{HouseholdID: actor.HouseholdID, ChoreID: id},
		)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(
			rota,
			func(m dbqueries.ListChoreMembersRow) bool { return m.UserID == userID },
		) {
			return g.ErrorInvalidInput
		}
		// the same person keeps the pushes they already had
		if userID == c.AssigneeID {
			return nil
		}
		return q.SetChoreTurn(
			ctx,
			dbqueries.SetChoreTurnParams{
				NextDue:     c.NextDue,
				AssigneeID:  userID,
				Handed:      true,
				ID:          id,
				HouseholdID: actor.HouseholdID,
			},
		)
	})
	if err == nil && userID != c.AssigneeID {
		s.pushChoreTurn(ctx, actor, c, userID, locales.LK_ChorePushAssignedBody)
	}
	return err
}

// pushChoreTurn tells to that the actor gave them chore c's turn, body gets the actor and the chore
func (s *DefaultService) pushChoreTurn(
	ctx context.Context,
	actor Membership,
	c dbqueries.Chore,
	to pgtype.UUID,
	body locales.LK,
) {
	if !to.Valid || to == actor.UserID {
		return
	}
	s.notifyAsync(
		ctx,
		actor,
		g.NotifyChores,
		[]pgtype.UUID{to},
		func(ctx context.Context, _ pgtype.UUID, actorName, household string) push.Message {
			return push.Message{
				Title: utils.T(ctx, locales.LK_ChorePushDueTitle, household),
				Body:  utils.T(ctx, body, actorName, c.Title),
				URL:   routes.URL(routes.Chore, c.HouseholdID, c.ID),
				Tag:   "chore-" + c.ID.String(),
			}
		},
	)
}

// MoveChoreMember moves userID one place up or down in the rota
func (s *DefaultService) MoveChoreMember(
	ctx context.Context,
	actor Membership,
	id, userID pgtype.UUID,
	up bool,
) error {
	return s.inTx(ctx, func(q *dbqueries.Queries) error {
		if _, err := lockChore(ctx, q, actor, id); err != nil {
			return err
		}
		rota, err := q.ListChoreMembers(
			ctx,
			dbqueries.ListChoreMembersParams{HouseholdID: actor.HouseholdID, ChoreID: id},
		)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(
			rota,
			func(m dbqueries.ListChoreMembersRow) bool { return m.UserID == userID },
		)
		if i < 0 {
			return g.ErrorNotFound
		}
		j := i + 1
		if up {
			j = i - 1
		}
		if j < 0 || j >= len(rota) {
			return nil
		}
		for _, p := range [][2]int{{i, j}, {j, i}} {
			if err := q.SetChoreMemberPosition(
				ctx,
				dbqueries.SetChoreMemberPositionParams{
					Position:    rota[p[1]].Position,
					ChoreID:     id,
					HouseholdID: actor.HouseholdID,
					UserID:      rota[p[0]].UserID,
				},
			); err != nil {
				return err
			}
		}
		return nil
	})
}

// NotifyChoresDue pushes the assignees of due chores at their household's reminder hour,
// and once more the day after
func (s *DefaultService) NotifyChoresDue(ctx context.Context) error {
	rows, err := s.db.ListChoresToNotify(ctx)
	if err != nil {
		return err
	}
	for _, r := range rows {
		title, body := locales.LK_ChorePushDueTitle, locales.LK_ChorePushDueBody
		// claimed first, so two runs at once cannot both push
		var n int64
		if r.Due {
			n, err = s.db.ClaimChoreNotified(
				ctx,
				dbqueries.ClaimChoreNotifiedParams{
					Overdue:    r.Overdue,
					ID:         r.ID,
					NextDue:    r.NextDue,
					AssigneeID: r.AssigneeID,
				},
			)
		} else {
			title, body = locales.LK_ChorePushNudgeTitle, locales.LK_ChorePushNudgeBody
			n, err = s.db.ClaimChoreNudged(
				ctx,
				dbqueries.ClaimChoreNudgedParams{
					ID:         r.ID,
					NextDue:    r.NextDue,
					AssigneeID: r.AssigneeID,
				},
			)
		}
		if err != nil {
			return err
		}
		if n == 0 {
			continue
		}
		assignee, err := s.db.GetActiveMembership(
			ctx,
			dbqueries.GetActiveMembershipParams{HouseholdID: r.HouseholdID, UserID: r.AssigneeID},
		)
		if err != nil {
			// left since the list was read, the trigger moved the turn on
			if err = noRowsAs(err, nil); err != nil {
				return err
			}
			continue
		}
		s.notifyAsync(
			ctx,
			assignee,
			g.NotifyChores,
			[]pgtype.UUID{r.AssigneeID},
			func(ctx context.Context, _ pgtype.UUID, _, household string) push.Message {
				return push.Message{
					Title: utils.T(ctx, title, household),
					Body:  utils.T(ctx, body, r.Title, utils.FormatDate(ctx, r.NextDue.Time)),
					URL:   routes.URL(routes.Chore, r.HouseholdID, r.ID),
					Tag:   "chore-" + r.ID.String(),
				}
			},
		)
	}
	return nil
}
