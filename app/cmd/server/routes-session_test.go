package main

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"roommates/internal/db"
	"roommates/internal/routes"
	"roommates/internal/sessions"

	"github.com/gin-gonic/gin"
)

// TestActivityExtendsSession checks the signed-in middleware moves expires_on forward only
// when the session was last refreshed more than a day ago, see [sessions.Session.Refresh]
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestActivityExtendsSession(t *testing.T) {
	r, _, signIn := newRouteTest(t)
	pool := db.TestPool(t)
	const backdatePath = "/test-session-backdate"
	r.GET(backdatePath, func(c *gin.Context) {
		s := sessions.FromGinContext(c)
		s.Session.Set(sessions.KeyRefreshedAt, time.Now().Add(-48*time.Hour).Unix())
		s.Save()
	})
	userID, cookies := signIn("user")
	// a week out would not show a refresh, so start from 5 days
	setFiveDays := func() time.Time {
		t.Helper()
		var expires time.Time
		err := pool.QueryRow(
			t.Context(),
			"UPDATE http_sessions SET expires_on = now() + interval '5 days' "+
				"WHERE user_id = $1 RETURNING expires_on",
			userID,
		).Scan(&expires)
		if err != nil {
			t.Fatal(err)
		}
		return expires
	}
	expiresOn := func() time.Time {
		t.Helper()
		var expires time.Time
		err := pool.QueryRow(
			t.Context(),
			"SELECT expires_on FROM http_sessions WHERE user_id = $1",
			userID,
		).Scan(&expires)
		if err != nil {
			t.Fatal(err)
		}
		return expires
	}

	before := setFiveDays()
	if w := send(r, http.MethodGet, routes.Home, nil, cookies); w.Code != http.StatusOK {
		t.Fatalf("home got %d, want 200", w.Code)
	}
	if got := expiresOn(); !got.Equal(before) {
		t.Errorf("refreshed today: expires_on moved from %v to %v", before, got)
	}

	send(r, http.MethodGet, backdatePath, nil, cookies)
	before = setFiveDays()
	w := send(r, http.MethodGet, routes.Home, nil, cookies)
	if w.Code != http.StatusOK {
		t.Fatalf("home got %d, want 200", w.Code)
	}
	if got := expiresOn(); !got.After(before.Add(24 * time.Hour)) {
		t.Errorf("refreshed 2 days ago: expires_on %v, want about a week out", got)
	}
	renewed := false
	for _, c := range w.Result().Cookies() {
		renewed = renewed || (c.Name == sessions.SessionNamePostgreSQL && c.MaxAge > 0)
	}
	if !renewed {
		t.Error("home did not send the session cookie again with a MaxAge")
	}
}

// TestSignOutEverywhereEndsRealSession signs in through the real route, sign-out everywhere and
// a password reset find the session by the user_id that sessions.Login sets on its row,
// and an open live stream sees it gone through Session.Stored
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestSignOutEverywhereEndsRealSession(t *testing.T) {
	r, service, signIn := newRouteTest(t)
	const storedPath = "/test-session-stored"
	r.GET(storedPath, func(c *gin.Context) {
		s := sessions.FromGinContext(c)
		stored, err := s.Stored(c)
		if err != nil {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.String(http.StatusOK, strconv.FormatBool(stored))
	})
	stored := func(cookies []*http.Cookie) string {
		t.Helper()
		return send(r, http.MethodGet, storedPath, nil, cookies).Body.String()
	}

	userID, cookies := signIn("user")
	if w := send(r, http.MethodGet, routes.Home, nil, cookies); w.Code != http.StatusOK {
		t.Fatalf("signed in home got %d, want 200", w.Code)
	}
	if got := stored(cookies); got != "true" {
		t.Fatalf("Stored after sign-in got %q, want true", got)
	}
	if err := service.SignOutEverywhere(t.Context(), userID); err != nil {
		t.Fatal(err)
	}
	if got := stored(cookies); got != "false" {
		t.Fatalf("Stored after sign-out everywhere got %q, want false", got)
	}
	if w := send(
		r,
		http.MethodGet,
		routes.Home,
		nil,
		cookies,
	); w.Code != http.StatusSeeOther ||
		w.Header().Get("Location") != routes.Login {
		t.Fatalf(
			"after sign-out everywhere got %d to %q, want a redirect to %s",
			w.Code,
			w.Header().Get("Location"),
			routes.Login,
		)
	}
}
