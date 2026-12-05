package pages

import (
	"context"
	"strings"
	"testing"

	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/services"
	"roommates/internal/utils"

	"github.com/invopop/ctxi18n"
	"github.com/jackc/pgx/v5/pgtype"
)

// the hidden fields are what ties a new expense to the shopping items it paid for
func TestExpenseEditorCarriesTheItemLink(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), string(locales.Default))
	if err != nil {
		t.Fatal(err)
	}
	list, item := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	}
	actor := services.Membership{
		HouseholdID:        pgtype.UUID{},
		UserID:             pgtype.UUID{},
		Role:               "",
		Currency:           "",
		UnreadMessages:     0,
		PendingSettlements: 0,
		DeletedAt:          pgtype.Timestamptz{},
	}
	in := services.ExpenseInput{
		Title:      "",
		Amount:     "",
		Category:   "groceries",
		IncurredOn: "2026-10-01",
		Custom:     false,
		Members:    nil,
		Shares:     nil,
		ListID:     list,
		ItemID:     item,
	}
	members := []dbqueries.ListActiveMembersRow{
		{UserID: item, Username: "Ben", AvatarKey: nil, Role: "", JoinedAt: pgtype.Timestamptz{}},
	}
	var b strings.Builder
	if err := ExpenseEditor(actor, members, nil, in, "", "").Render(ctx, &b); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`name="list" value="` + list.String() + `"`,
		`name="item" value="` + item.String() + `"`,
		`name="incurred_on" value="2026-10-01"`,
		`data-date-input="expense-date"`,
		`id="expense-date-text"`,
		`id="expense-date-popover-trigger"`,
		`id="expense-category-trigger"`,
		`name="category" value="groceries"`,
		`name="member" value="` + item.String() + `"`,
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("the form does not have %s", want)
		}
	}
}

// the stamp tells everyone nothing is owed, so it must not show over a debt or a payment
func TestHouseholdExpensesSettledStamp(t *testing.T) {
	t.Parallel()
	locales.LoadLocales()
	ctx, err := ctxi18n.WithLocale(context.Background(), string(locales.Default))
	if err != nil {
		t.Fatal(err)
	}
	you, ben := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	}
	actor := services.Membership{
		HouseholdID:        pgtype.UUID{},
		UserID:             you,
		Role:               "",
		Currency:           "EUR",
		UnreadMessages:     0,
		PendingSettlements: 0,
		DeletedAt:          pgtype.Timestamptz{},
	}
	expenses := []dbqueries.ListExpensesRow{
		{ID: pgtype.UUID{}, Category: "other", Title: "Bread", AmountCents: 1, Currency: "EUR",
			IncurredOn: pgtype.Date{}, PayerID: ben, PayerName: "Ben", FullyPaid: false},
	}
	debts := []services.Debt{
		{From: you, FromName: "", To: ben, ToName: "Ben", Cents: 1, Items: nil},
	}
	pending := []dbqueries.ListPendingSettlementsRow{
		{
			ID:          pgtype.UUID{},
			FromUser:    you,
			FromName:    "",
			ToUser:      ben,
			ToName:      "Ben",
			AmountCents: 1,
			Currency:    "EUR",
			Method:      nil,
			Note:        "",
			CreatedAt:   pgtype.Timestamptz{},
		},
	}
	for _, tc := range []struct {
		name string
		o    services.ExpensesOverview
		want bool
	}{
		{"all paid, none listed", services.ExpensesOverview{Debts: nil, Pending: nil, Expenses: nil, HasExpenses: true}, true},
		{"a debt", services.ExpensesOverview{Debts: debts, Pending: nil, Expenses: expenses, HasExpenses: true}, false},
		{"a pending payment", services.ExpensesOverview{Debts: nil, Pending: pending, Expenses: expenses, HasExpenses: true}, false},
		{"nothing yet", services.ExpensesOverview{Debts: nil, Pending: nil, Expenses: nil, HasExpenses: false}, false},
	} {
		var b strings.Builder
		if err := HouseholdExpenses(
			actor,
			tc.o,
			services.ExpenseFilter{Query: "", Show: ""},
			SettleSlip{To: "", Amount: "", Method: "", Note: "", Error: ""},
			nil,
		).Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(
			b.String(),
			utils.T(ctx, locales.LK_ExpensesSettled),
		); got != tc.want {
			t.Errorf("%s: stamp shown %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestYoursFirst(t *testing.T) {
	t.Parallel()
	you, ben, cleo, dan := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	},
		pgtype.UUID{
			Bytes: [16]byte{3},
			Valid: true,
		}, pgtype.UUID{
			Bytes: [16]byte{4},
			Valid: true,
		}
	actor := services.Membership{
		HouseholdID:        pgtype.UUID{},
		UserID:             you,
		Role:               "",
		Currency:           "",
		UnreadMessages:     0,
		PendingSettlements: 0,
		DeletedAt:          pgtype.Timestamptz{},
	}
	debt := func(from, to pgtype.UUID, cents int64) services.Debt {
		return services.Debt{From: from, FromName: "", To: to, ToName: "", Cents: cents, Items: nil}
	}
	debts := []services.Debt{
		debt(ben, cleo, 1),
		debt(you, ben, 2),
		debt(cleo, dan, 3),
		debt(dan, you, 4),
	}
	got := yoursFirst(debts, actor)
	for i, want := range []int64{2, 4, 1, 3} {
		if got[i].Cents != want {
			t.Errorf("place %d: got the debt of %d, want %d", i, got[i].Cents, want)
		}
	}
	if debts[0].Cents != 1 {
		t.Error("the overview's slice was reordered")
	}
}

func TestItemClass(t *testing.T) {
	t.Parallel()
	ben, you, other := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{3},
		Valid: true,
	}
	actor := services.Membership{
		HouseholdID:        pgtype.UUID{},
		UserID:             you,
		Role:               "",
		Currency:           "",
		UnreadMessages:     0,
		PendingSettlements: 0,
		DeletedAt:          pgtype.Timestamptz{},
	}
	youOwe := services.Debt{From: you, FromName: "", To: ben, ToName: "", Cents: 1, Items: nil}
	owesYou := services.Debt{From: ben, FromName: "", To: you, ToName: "", Cents: 1, Items: nil}
	others := services.Debt{From: ben, FromName: "", To: other, ToName: "", Cents: 1, Items: nil}
	for _, tc := range []struct {
		name  string
		d     services.Debt
		cents int64
		want  string
	}{
		{"you owe more", youOwe, 5, "text-against"},
		{"you paid some off", youOwe, -5, "text-favour"},
		{"owed more to you", owesYou, 5, "text-favour"},
		{"owed less to you", owesYou, -5, "text-against"},
		{"not yours", others, 5, ""},
	} {
		if got := itemClass(actor, tc.d, tc.cents); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}

// a payment waiting to be confirmed is left out of the prefill, so accepting it cannot overpay
func TestIPaidAmountLeavesOutPending(t *testing.T) {
	t.Parallel()
	a, b, c := pgtype.UUID{
		Bytes: [16]byte{1},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{2},
		Valid: true,
	}, pgtype.UUID{
		Bytes: [16]byte{3},
		Valid: true,
	}
	//exhaustruct:ignore
	debt := services.Debt{From: a, To: b, Cents: 575}
	pending := func(from, to pgtype.UUID, cents int64) dbqueries.ListPendingSettlementsRow {
		//exhaustruct:ignore
		return dbqueries.ListPendingSettlementsRow{FromUser: from, ToUser: to, AmountCents: cents}
	}
	for _, tc := range []struct {
		name    string
		pending []dbqueries.ListPendingSettlementsRow
		want    string
	}{
		{"none", nil, "5.75"},
		{"pending to the same member", []dbqueries.ListPendingSettlementsRow{pending(a, b, 300)}, "2.75"},
		{"other pairs do not count", []dbqueries.ListPendingSettlementsRow{pending(a, c, 300), pending(b, a, 100)}, "5.75"},
		{"all of it pending", []dbqueries.ListPendingSettlementsRow{pending(a, b, 575)}, ""},
		{"more than it pending", []dbqueries.ListPendingSettlementsRow{pending(a, b, 500), pending(a, b, 200)}, ""},
	} {
		if got := iPaidAmount(debt, tc.pending); got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.name, got, tc.want)
		}
	}
}
