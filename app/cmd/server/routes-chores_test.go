package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	g "roommates/internal/config"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/web/pages"
)

// a turn action posted from the chore's page answers with that page, one from the list with the
// list, and both move the turn on
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestChoreTurnActionAnswersWithItsPage(t *testing.T) {
	r, service, signIn := newRouteTest(t)
	userID, cookies := signIn("member")
	householdID, err := service.CreateHousehold(t.Context(), userID, "Flat", "")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := service.GetMembership(t.Context(), householdID, userID)
	if err != nil {
		t.Fatal(err)
	}
	in := services.ChoreInput{
		Title:    "Bins",
		Rotation: g.RotationFixed,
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
		Members:  []pgtype.UUID{userID},
		Assignee: userID,
		Shown:    services.ChoreTurn{},
	}
	choreID, err := service.CreateChore(t.Context(), actor, in)
	if err != nil {
		t.Fatal(err)
	}

	// an action as the buttons post it: the turn they were shown with, and "page" on the chore's
	// page
	turn := func(route, page string) string {
		d, err := service.GetChore(t.Context(), actor, choreID)
		if err != nil {
			t.Fatal(err)
		}
		form := url.Values{
			"due":      {d.Chore.NextDue.Format(time.DateOnly)},
			"assignee": {d.Chore.AssigneeID.String()},
		}
		if page != "" {
			form.Set("page", page)
		}
		req := httptest.NewRequest(
			http.MethodPost,
			routes.URL(route, householdID, choreID),
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set(g.HHK_HXRequest.String(), "true")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("page %q: status %d", page, w.Code)
		}
		return w.Body.String()
	}
	nextDue := func() time.Time {
		d, err := service.GetChore(t.Context(), actor, choreID)
		if err != nil {
			t.Fatal(err)
		}
		return d.Chore.NextDue
	}

	before := nextDue()
	body := turn(routes.ChoreDone, pages.ChoreOnPage)
	if !strings.Contains(body, `id="chore-rota"`) || !strings.Contains(body, `id="chore-edit"`) ||
		strings.Contains(body, `id="chores"`) {
		t.Error("a Done from the chore's page does not answer with that page")
	}
	afterPage := nextDue()
	if !afterPage.After(before) {
		t.Error("a Done from the chore's page did not move the turn on")
	}

	body = turn(routes.ChoreSkip, "")
	if !strings.Contains(body, `id="chores"`) || strings.Contains(body, `id="chore-rota"`) {
		t.Error("a Skip from the list does not answer with the list")
	}
	if !nextDue().After(afterPage) {
		t.Error("a Skip from the list did not move the turn on")
	}
}
