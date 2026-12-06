package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	g "roommates/internal/config"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/web/pages"
)

// only the "Load more" swap continues the last day out of band: the same page opened on its own
// (new tab, live refetch) has no list of that day to add to, so it names the day itself
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestActivityMoreContinuesOnlyForTheButton(t *testing.T) {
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
	// one row more than a page, all on today, so the second page continues the first one's day
	for i := range services.ActivityPageSize + 1 {
		in := services.NoteInput{Title: "Note " + strconv.Itoa(i), BodyMD: "", Private: false}
		if _, err := service.CreateNote(t.Context(), actor, in, nil); err != nil {
			t.Fatal(err)
		}
	}
	rows, _, err := service.ListActivity(t.Context(), actor, services.Cursor{})
	if err != nil {
		t.Fatal(err)
	}
	last := rows[len(rows)-1]
	cursor := services.Cursor{At: last.CreatedAt, ID: last.ID}
	path := routes.URL(routes.HouseholdActivity, householdID) + "?before=" + cursor.String()

	get := func(hxTarget string) string {
		req := httptest.NewRequest(http.MethodGet, path, http.NoBody)
		if hxTarget != "" {
			req.Header.Set(g.HHK_HXRequest.String(), "true")
			req.Header.Set(g.HHK_HXTarget.String(), hxTarget)
		}
		for _, c := range cookies {
			req.AddCookie(c)
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("HX-Target %q: status %d", hxTarget, w.Code)
		}
		return w.Body.String()
	}

	const oob, dayList = `hx-swap-oob="beforeend:#activity-day-`, `id="activity-day-`
	if body := get(pages.ActivityMoreID); !strings.Contains(body, oob) ||
		strings.Contains(body, dayList) {
		t.Error("the Load more swap does not add its rows to the day already on screen")
	}
	for _, target := range []string{"", "activity"} {
		if body := get(target); strings.Contains(body, oob) || !strings.Contains(body, dayList) {
			t.Errorf("HX-Target %q: the page does not name its first day", target)
		}
	}
}
