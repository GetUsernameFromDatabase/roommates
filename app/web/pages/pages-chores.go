package pages

import (
	"context"
	"slices"
	"strings"
	"time"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/services"
	"roommates/internal/utils"
	"roommates/web/components/icon"
	selectcomp "roommates/web/components/select"

	"github.com/a-h/templ"
	"github.com/jackc/pgx/v5/pgtype"
)

// ChoreForm is what a chore form shows besides the chore: what was typed, the error of the last
// submit and where it belongs, and whether the new chore section is open
type ChoreForm struct {
	Input   services.ChoreInput
	Message string
	// a services.FieldChore* name, "" for an error that belongs to no field
	Field string
	Saved bool
	Open  bool
}

// choreWeek is the weekdays in the order the form shows them
var choreWeek = []time.Weekday{
	time.Monday,
	time.Tuesday,
	time.Wednesday,
	time.Thursday,
	time.Friday,
	time.Saturday,
	time.Sunday,
}

var choreWeekdayLong = map[time.Weekday]locales.LK{
	time.Monday:    locales.LK_ChoresWeekdayMon,
	time.Tuesday:   locales.LK_ChoresWeekdayTue,
	time.Wednesday: locales.LK_ChoresWeekdayWed,
	time.Thursday:  locales.LK_ChoresWeekdayThu,
	time.Friday:    locales.LK_ChoresWeekdayFri,
	time.Saturday:  locales.LK_ChoresWeekdaySat,
	time.Sunday:    locales.LK_ChoresWeekdaySun,
}

var choreWeekdayShort = map[time.Weekday]locales.LK{
	time.Monday:    locales.LK_ChoresWeekdayShortMon,
	time.Tuesday:   locales.LK_ChoresWeekdayShortTue,
	time.Wednesday: locales.LK_ChoresWeekdayShortWed,
	time.Thursday:  locales.LK_ChoresWeekdayShortThu,
	time.Friday:    locales.LK_ChoresWeekdayShortFri,
	time.Saturday:  locales.LK_ChoresWeekdayShortSat,
	time.Sunday:    locales.LK_ChoresWeekdayShortSun,
}

// choreEveryValue is the schedule control's value for an "every N" chore, its unit is the select's
const choreEveryValue = "every"

var choreScheduleOptions = []segmentOption{
	{Value: g.ChoreUnitWeekdays, Label: locales.LK_ChoresScheduleWeekdaysOption},
	{Value: choreEveryValue, Label: locales.LK_ChoresScheduleEveryOption},
}

var choreUnitKeys = map[string]locales.LK{
	g.ChoreUnitDay:   locales.LK_ChoresUnitDay,
	g.ChoreUnitWeek:  locales.LK_ChoresUnitWeek,
	g.ChoreUnitMonth: locales.LK_ChoresUnitMonth,
}

var choreRotationKeys = map[string][2]locales.LK{
	g.RotationFixed: {locales.LK_ChoresRotationFixed, locales.LK_ChoresRotationFixedHint},
	g.RotationLeastRecent: {
		locales.LK_ChoresRotationLeastRecent,
		locales.LK_ChoresRotationLeastRecentHint,
	},
	g.RotationManual: {locales.LK_ChoresRotationManual, locales.LK_ChoresRotationManualHint},
}

// choreDay is the calendar day of t, so a due date and the household's today compare by day
func choreDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
}

// choreDoneItems are the days a Done can count for, "Fri 4.12" with "(extra)" on a day before the
// turn's, and the one picked by default, none for a chore with no choice
func choreDoneItems(
	ctx context.Context,
	c services.Chore,
) (items []selectcomp.ItemData, def string) {
	days, defDay := c.DoneDays()
	if len(days) < 2 {
		return nil, ""
	}
	for _, d := range days {
		label := utils.T(ctx, choreWeekdayShort[d.Weekday()]) + " " + utils.FormatDate(ctx, d)
		if d.Before(c.NextDue) {
			label = utils.T(ctx, locales.LK_ChoresDoneDayExtra, label)
		}
		items = append(items, selectcomp.ItemData{Value: d.Format(time.DateOnly), Label: label})
	}
	return items, defDay.Format(time.DateOnly)
}

// choreDue is when the chore is next due, "Today", "Tomorrow" or the date, overdue for a past day
func choreDue(ctx context.Context, c services.Chore) (label string, overdue bool) {
	days := int(choreDay(c.NextDue).Sub(choreDay(c.Today)).Hours() / 24)
	date := utils.FormatDate(ctx, c.NextDue)
	switch {
	case days < 0:
		return utils.T(ctx, locales.LK_ChoresDueOverdue, date), true
	case days == 0:
		return utils.T(ctx, locales.LK_ChoresDueToday), false
	case days == 1:
		return utils.T(ctx, locales.LK_ChoresDueTomorrow), false
	}
	return utils.T(ctx, locales.LK_ChoresDueDate, date), false
}

// choreSchedule is a short line of how often the chore comes round
func choreSchedule(ctx context.Context, c services.Chore) string {
	switch {
	case c.Unit == g.ChoreUnitDay && c.Every == 1:
		return utils.T(ctx, locales.LK_ChoresScheduleDay)
	case c.Unit == g.ChoreUnitDay:
		return utils.T(ctx, locales.LK_ChoresScheduleDays, c.Every)
	case c.Unit == g.ChoreUnitWeek && c.Every == 1:
		return utils.T(ctx, locales.LK_ChoresScheduleWeek)
	case c.Unit == g.ChoreUnitWeek:
		return utils.T(ctx, locales.LK_ChoresScheduleWeeks, c.Every)
	case c.Unit == g.ChoreUnitMonth && c.Every == 1:
		return utils.T(ctx, locales.LK_ChoresScheduleMonth)
	case c.Unit == g.ChoreUnitMonth:
		return utils.T(ctx, locales.LK_ChoresScheduleMonths, c.Every)
	}
	var names []string
	for _, d := range choreWeek {
		for _, w := range c.Weekdays {
			if w == d {
				names = append(names, utils.T(ctx, choreWeekdayShort[d]))
			}
		}
	}
	return utils.T(ctx, locales.LK_ChoresScheduleWeekdays, strings.Join(names, ", "))
}

// choreTurn is whose turn it is, the viewer's own as "Your turn"
func choreTurn(ctx context.Context, actor services.Membership, c services.Chore) string {
	switch {
	case !c.AssigneeID.Valid:
		return utils.T(ctx, locales.LK_ChoresTurnNone)
	case c.AssigneeID == actor.UserID:
		return utils.T(ctx, locales.LK_ChoresTurnYou)
	}
	return utils.T(ctx, locales.LK_ChoresTurn, utils.MemberName(ctx, c.AssigneeName))
}

// choreCanPass says whether the viewer can hand their own turn on:
// not in a manual chore or a rota of one
func choreCanPass(actor services.Membership, c services.Chore) bool {
	return c.AssigneeID == actor.UserID && c.Rotation != g.RotationManual && len(c.Members) > 1
}

// choreCanTake says whether the viewer can make the turn theirs:
// it is someone else's or nobody's and they are in the rota
func choreCanTake(actor services.Membership, c services.Chore) bool {
	return c.AssigneeID != actor.UserID &&
		slices.ContainsFunc(
			c.Members,
			func(m services.ChoreMember) bool { return m.UserID == actor.UserID },
		)
}

// choreLogLine is "Mari did it", for another's turn "Mari did it for Jaan"; when it was done is
// the line under it
func choreLogLine(ctx context.Context, e services.ChoreLogEntry) string {
	who := utils.MemberName(ctx, e.UserName)
	assignee := utils.MemberName(ctx, e.AssigneeName)
	switch {
	case e.Kind == g.ChorePassed && e.NextAssigneeName != "":
		return utils.T(
			ctx,
			locales.LK_ChoresLogPassedTo,
			who,
			utils.MemberName(ctx, e.NextAssigneeName),
		)
	case e.Kind == g.ChorePassed:
		return utils.T(ctx, locales.LK_ChoresLogPassed, who)
	case e.Kind == g.ChoreTaken && e.AssigneeName != "":
		return utils.T(ctx, locales.LK_ChoresLogTakenFrom, who, assignee)
	case e.Kind == g.ChoreTaken:
		return utils.T(ctx, locales.LK_ChoresLogTaken, who)
	// a skip names the date it dropped
	case e.Kind == g.ChoreSkipped && e.ForOther:
		return utils.T(
			ctx,
			locales.LK_ChoresLogSkippedFor,
			who,
			assignee,
			utils.FormatDate(ctx, e.Due),
		)
	case e.Kind == g.ChoreSkipped:
		return utils.T(ctx, locales.LK_ChoresLogSkipped, who, utils.FormatDate(ctx, e.Due))
	case e.ForOther:
		return utils.T(ctx, locales.LK_ChoresLogDoneFor, who, assignee)
	}
	return utils.T(ctx, locales.LK_ChoresLogDone, who)
}

// choreLogIcon marks the kind of a history entry, done in the primary colour so the work stands out
func choreLogIcon(kind string) templ.Component {
	props := icon.Props{
		Size:       16,
		Class:      "mt-0.5 shrink-0 text-muted-foreground",
		Attributes: templ.Attributes{"aria-hidden": "true"},
	}
	switch kind {
	case g.ChoreSkipped:
		return icon.CalendarX(props)
	case g.ChorePassed:
		return icon.Forward(props)
	case g.ChoreTaken:
		return icon.UserRoundCheck(props)
	}
	props.Class = "mt-0.5 shrink-0 text-primary"
	return icon.Check(props)
}

// ChoreUndo is the log entry of a chore that a toast offers to take back, the zero value none
type ChoreUndo struct {
	ChoreID pgtype.UUID
	LogID   pgtype.UUID
}

// ChoreOnPage is the "page" an Undo or a turn action posts from the chore's page, the list's
// posts none
const ChoreOnPage = "chore"

// choreSwap is the htmx attributes of an Undo or turn action form: the list's swap, or the
// chore page's rota
func choreSwap(action string, onPage bool) templ.Attributes {
	if onPage {
		return choreSwapRota(action)
	}
	return choreSwapList(action)
}

// choreMemberPicked says whether userID is in the form's rota
func choreMemberPicked(in services.ChoreInput, userID pgtype.UUID) bool {
	return slices.Contains(in.Members, userID)
}

// choreMemberOrder is the rota in its order and then the other members, the form posts the
// ticked ones in this order, so saving keeps the order set with the arrows
func choreMemberOrder(
	in services.ChoreInput,
	members []dbqueries.ListActiveMembersRow,
) []dbqueries.ListActiveMembersRow {
	pos := func(m dbqueries.ListActiveMembersRow) int {
		if i := slices.Index(in.Members, m.UserID); i >= 0 {
			return i
		}
		return len(in.Members)
	}
	out := slices.Clone(members)
	slices.SortStableFunc(
		out,
		func(a, b dbqueries.ListActiveMembersRow) int { return pos(a) - pos(b) },
	)
	return out
}

// choreSwapList is what an action on a card swaps: the list, and the toast outside it
func choreSwapList(action string) templ.Attributes {
	return templ.Attributes{
		"hx-post":       action,
		"hx-target":     "#chores",
		"hx-select":     "#chores",
		"hx-select-oob": "#chores-notice",
		"hx-swap":       "outerHTML",
		// not the Done form's day picker, which is a button too and comes first
		"hx-disabled-elt": "find button[type=submit]",
	}
}

// choreSwapRota is [choreSwapList] for the rota of the chore page, the edit form comes along
// so its members' order and assignee match and a later save does not undo the change
func choreSwapRota(action string) templ.Attributes {
	return templ.Attributes{
		"hx-post":       action,
		"hx-target":     "#chore-rota",
		"hx-select":     "#chore-rota",
		"hx-select-oob": "#chore-notice, #chore-edit",
		"hx-swap":       "outerHTML",
		// not the Done form's day picker, which is a button too and comes first
		"hx-disabled-elt": "find button[type=submit]",
	}
}
