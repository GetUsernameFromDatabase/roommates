package pages

import (
	"context"
	"time"

	g "roommates/internal/config"
	"roommates/internal/locales"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/internal/utils"

	"github.com/jackc/pgx/v5/pgtype"
)

// activityKey is the sentence of a kind, said of someone else and of the viewer
type activityKey struct{ them, you locales.LK }

var activityKeys = map[string]activityKey{
	g.ActExpenseAdded: {
		locales.LK_ActivityExpenseAdded,
		locales.LK_ActivityExpenseAddedYou,
	},
	g.ActExpenseEdited: {
		locales.LK_ActivityExpenseEdited,
		locales.LK_ActivityExpenseEditedYou,
	},
	g.ActExpenseDeleted: {
		locales.LK_ActivityExpenseDeleted,
		locales.LK_ActivityExpenseDeletedYou,
	},
	g.ActSharePaid:   {locales.LK_ActivitySharePaid, locales.LK_ActivitySharePaidYou},
	g.ActShareUnpaid: {locales.LK_ActivityShareUnpaid, locales.LK_ActivityShareUnpaidYou},
	g.ActSettlementRequested: {
		locales.LK_ActivitySettlementRequested,
		locales.LK_ActivitySettlementRequestedYou,
	},
	g.ActSettlementConfirmed: {
		locales.LK_ActivitySettlementConfirmed,
		locales.LK_ActivitySettlementConfirmedYou,
	},
	g.ActSettlementDeclined: {
		locales.LK_ActivitySettlementDeclined,
		locales.LK_ActivitySettlementDeclinedYou,
	},
	g.ActRecurringAdded: {
		locales.LK_ActivityRecurringAdded,
		locales.LK_ActivityRecurringAddedYou,
	},
	g.ActRecurringEdited: {
		locales.LK_ActivityRecurringEdited,
		locales.LK_ActivityRecurringEditedYou,
	},
	g.ActRecurringDeleted: {
		locales.LK_ActivityRecurringDeleted,
		locales.LK_ActivityRecurringDeletedYou,
	},
	g.ActRecurringSkipped: {
		locales.LK_ActivityRecurringSkipped,
		locales.LK_ActivityRecurringSkippedYou,
	},
	g.ActListCreated: {locales.LK_ActivityListCreated, locales.LK_ActivityListCreatedYou},
	g.ActListRenamed: {locales.LK_ActivityListRenamed, locales.LK_ActivityListRenamedYou},
	g.ActListDeleted: {locales.LK_ActivityListDeleted, locales.LK_ActivityListDeletedYou},
	g.ActItemBought:  {locales.LK_ActivityItemBought, locales.LK_ActivityItemBoughtYou},
	g.ActItemsCleared: {
		locales.LK_ActivityItemsCleared,
		locales.LK_ActivityItemsClearedYou,
	},
	g.ActNoteCreated: {locales.LK_ActivityNoteCreated, locales.LK_ActivityNoteCreatedYou},
	g.ActNoteEdited:  {locales.LK_ActivityNoteEdited, locales.LK_ActivityNoteEditedYou},
	g.ActNoteDeleted: {locales.LK_ActivityNoteDeleted, locales.LK_ActivityNoteDeletedYou},
	g.ActFileUploaded: {
		locales.LK_ActivityFileUploaded,
		locales.LK_ActivityFileUploadedYou,
	},
	g.ActFileRemoved: {locales.LK_ActivityFileRemoved, locales.LK_ActivityFileRemovedYou},
	g.ActMemberJoined: {
		locales.LK_ActivityMemberJoined,
		locales.LK_ActivityMemberJoinedYou,
	},
	g.ActMemberLeft: {locales.LK_ActivityMemberLeft, locales.LK_ActivityMemberLeftYou},
	g.ActMemberRemoved: {
		locales.LK_ActivityMemberRemoved,
		locales.LK_ActivityMemberRemovedYou,
	},
	g.ActMemberPromoted: {
		locales.LK_ActivityMemberPromoted,
		locales.LK_ActivityMemberPromotedYou,
	},
	g.ActOwnershipTransferred: {
		locales.LK_ActivityOwnershipTransferred,
		locales.LK_ActivityOwnershipTransferredYou,
	},
	g.ActSteppedDown: {locales.LK_ActivitySteppedDown, locales.LK_ActivitySteppedDownYou},
	g.ActHouseholdRenamed: {
		locales.LK_ActivityHouseholdRenamed,
		locales.LK_ActivityHouseholdRenamedYou,
	},
	g.ActCurrencyChanged: {
		locales.LK_ActivityCurrencyChanged,
		locales.LK_ActivityCurrencyChangedYou,
	},
	g.ActHouseholdDeleted: {
		locales.LK_ActivityHouseholdDeleted,
		locales.LK_ActivityHouseholdDeletedYou,
	},
	g.ActHouseholdRestored: {
		locales.LK_ActivityHouseholdRestored,
		locales.LK_ActivityHouseholdRestoredYou,
	},
	g.ActChoreAdded: {locales.LK_ActivityChoreAdded, locales.LK_ActivityChoreAddedYou},
	g.ActChoreDeleted: {
		locales.LK_ActivityChoreDeleted,
		locales.LK_ActivityChoreDeletedYou,
	},
	g.ActChoreDone: {locales.LK_ActivityChoreDone, locales.LK_ActivityChoreDoneYou},
	g.ActChoreSkipped: {
		locales.LK_ActivityChoreSkipped,
		locales.LK_ActivityChoreSkippedYou,
	},
	g.ActChorePassed: {locales.LK_ActivityChorePassed, locales.LK_ActivityChorePassedYou},
	g.ActChoreTaken:  {locales.LK_ActivityChoreTaken, locales.LK_ActivityChoreTakenYou},
	g.ActEventAdded:  {locales.LK_ActivityEventAdded, locales.LK_ActivityEventAddedYou},
	g.ActEventDeleted: {
		locales.LK_ActivityEventDeleted,
		locales.LK_ActivityEventDeletedYou,
	},
}

var activityChoreTakenNobody = activityKey{
	locales.LK_ActivityChoreTakenNobody,
	locales.LK_ActivityChoreTakenNobodyYou,
}

// activityText is the sentence of a row, "Mari added the expense Rent", the amount is not in it,
// see [activityAmount]; the viewer's own rows use the "you" key ("You added the expense Rent")
func activityText(ctx context.Context, actor services.Membership, r services.ActivityRow) string {
	someone := utils.T(ctx, locales.LK_ActivitySomeone)
	who, target := someone, someone
	keys := activityKeys[r.Kind]
	// a take of nobody's turn was taken from no one, not from "someone"
	if r.Kind == g.ActChoreTaken && !r.TargetUserID.Valid {
		keys = activityChoreTakenNobody
	}
	key := keys.them
	if r.ActorName != nil {
		who = utils.MemberName(ctx, *r.ActorName)
		if r.ActorID == actor.UserID {
			key = keys.you
		}
	}
	if r.TargetName != nil {
		target = utils.MemberName(ctx, *r.TargetName)
	}
	return utils.T(ctx, key, who, r.Title, target)
}

// activityAmount is the money of a row, "" when it has none
func activityAmount(ctx context.Context, r services.ActivityRow) string {
	if r.AmountCents == nil || r.Currency == nil {
		return ""
	}
	return utils.FormatMoney(ctx, *r.AmountCents, *r.Currency)
}

// activityIcons is the [navIcon] of each kind, the section its subject is in
var activityIcons = map[string]string{
	g.ActExpenseAdded:         SectionExpenses,
	g.ActExpenseEdited:        SectionExpenses,
	g.ActExpenseDeleted:       SectionExpenses,
	g.ActSharePaid:            SectionExpenses,
	g.ActShareUnpaid:          SectionExpenses,
	g.ActSettlementRequested:  SectionExpenses,
	g.ActSettlementConfirmed:  SectionExpenses,
	g.ActSettlementDeclined:   SectionExpenses,
	g.ActRecurringAdded:       SectionExpenses,
	g.ActRecurringEdited:      SectionExpenses,
	g.ActRecurringDeleted:     SectionExpenses,
	g.ActRecurringSkipped:     SectionExpenses,
	g.ActListCreated:          SectionShopping,
	g.ActListRenamed:          SectionShopping,
	g.ActListDeleted:          SectionShopping,
	g.ActItemBought:           SectionShopping,
	g.ActItemsCleared:         SectionShopping,
	g.ActNoteCreated:          SectionNotes,
	g.ActNoteEdited:           SectionNotes,
	g.ActNoteDeleted:          SectionNotes,
	g.ActFileUploaded:         SectionFiles,
	g.ActFileRemoved:          SectionFiles,
	g.ActChoreAdded:           SectionChores,
	g.ActChoreDeleted:         SectionChores,
	g.ActChoreDone:            SectionChores,
	g.ActChoreSkipped:         SectionChores,
	g.ActChorePassed:          SectionChores,
	g.ActChoreTaken:           SectionChores,
	g.ActEventAdded:           SectionCalendar,
	g.ActEventDeleted:         SectionCalendar,
	g.ActMemberJoined:         SectionPeople,
	g.ActMemberLeft:           SectionPeople,
	g.ActMemberRemoved:        SectionPeople,
	g.ActMemberPromoted:       SectionPeople,
	g.ActOwnershipTransferred: SectionPeople,
	g.ActSteppedDown:          SectionPeople,
	g.ActHouseholdRenamed:     SectionSettings,
	g.ActHouseholdDeleted:     SectionSettings,
	g.ActHouseholdRestored:    SectionSettings,
	g.ActCurrencyChanged:      SectionSettings,
}

// activityIcon is the [navIcon] name of a kind, "activity" for one without
func activityIcon(kind string) string {
	if name, ok := activityIcons[kind]; ok {
		return name
	}
	return SectionActivity
}

// activityChipClass is the chip around the icon of a kind, people events in the people colour
func activityChipClass(kind string) string {
	const chip = "flex size-7 shrink-0 items-center justify-center rounded-full "
	if activityIcon(kind) == SectionPeople {
		return chip + "bg-claim text-claim-foreground"
	}
	return chip + "bg-secondary text-muted-foreground"
}

// activityDay is the rows of one household day, Heading says whether it is named: not when the
// page continues the day of the one before it
type activityDay struct {
	Day     time.Time
	Heading bool
	Rows    []services.ActivityRow
}

// activityDays groups rows, newest first, by their day in loc; continues is any time of the day
// the page before ended on, zero for the first page
func activityDays(
	rows []services.ActivityRow,
	loc *time.Location,
	continues time.Time,
) []activityDay {
	var days []activityDay
	for _, r := range rows {
		day := choreDay(r.CreatedAt.Time.In(loc))
		if n := len(days); n > 0 && days[n-1].Day.Equal(day) {
			days[n-1].Rows = append(days[n-1].Rows, r)
			continue
		}
		days = append(days, activityDay{Day: day, Heading: true, Rows: []services.ActivityRow{r}})
	}
	if len(days) > 0 && !continues.IsZero() && days[0].Day.Equal(choreDay(continues)) {
		days[0].Heading = false
	}
	return days
}

// ActivityMoreID is the id of the "Load more" button's row, its request names it in HX-Target
const ActivityMoreID = "activity-more"

// activityDayID is the id of a day's list in [activityList], the target of a later page's rows
func activityDayID(day time.Time) string {
	return "activity-day-" + day.Format(time.DateOnly)
}

// activityDayHeading names a day: "Today", "Yesterday", else its weekday
func activityDayHeading(ctx context.Context, day, today time.Time) string {
	switch daysFrom(today, day) {
	case 0:
		return utils.T(ctx, locales.LK_ChoresDueToday)
	case -1:
		return utils.T(ctx, locales.LK_ActivityYesterday)
	}
	return utils.T(ctx, choreWeekdayLong[day.Weekday()])
}

// activityTime is the clock of a row in loc, "15:04"
func activityTime(r services.ActivityRow, loc *time.Location) string {
	return r.CreatedAt.Time.In(loc).Format("15:04")
}

// activityLink is where the row's subject is, "" when it is gone or has no page
func activityLink(householdID pgtype.UUID, r services.ActivityRow) string {
	id := r.SubjectID
	switch {
	case r.ExpenseExists:
		return routes.URL(routes.Expense, householdID, id)
	case r.ListExists:
		return routes.URL(routes.ShoppingList, householdID, id)
	case r.NoteExists:
		return routes.URL(routes.Note, householdID, id)
	case r.FileExists:
		return routes.URL(routes.File, householdID, id)
	case r.RecurringExists:
		return routes.URL(routes.Recurring, householdID)
	case r.ChoreExists:
		return routes.URL(routes.Chore, householdID, id)
	case r.EventExists:
		return routes.URL(routes.CalendarEvent, householdID, id)
	}
	return ""
}

// activityMoreURL loads the rows older than the last of rows
func activityMoreURL(householdID pgtype.UUID, rows []services.ActivityRow) string {
	last := rows[len(rows)-1]
	cursor := services.Cursor{At: last.CreatedAt, ID: last.ID}
	return routes.URL(routes.HouseholdActivity, householdID) + "?before=" + cursor.String()
}
