package main

import (
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	g "roommates/internal/config"
	"roommates/internal/db"
	"roommates/internal/db/dbqueries"
	"roommates/internal/events"
	"roommates/internal/handlers"
	"roommates/internal/locales"
	"roommates/internal/mailer"
	"roommates/internal/push"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/internal/sessions"
	"roommates/web/renderer"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

func randomUUID(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	return pgtype.UUID{Bytes: b, Valid: true}.String()
}

// newRouteTest is the app's router on the database named in TEST_POSTGRES_DB,
// signIn registers a user and logs them in through the real route.
// Tests that use it stay serial: it uses [testing.T.Setenv],
// [sessions.NewPostgreSessionStoreHandler] sets the package var sessionDB, and one store
// shared between tests would race too, because pgstore's New writes to the store on every
// request (MaxAge). Parallel would need sessionDB off the package var and a store per test,
// a production refactor to save about a second.
func newRouteTest(
	t *testing.T,
) (r *gin.Engine, service *services.DefaultService, signIn func(name string) (pgtype.UUID, []*http.Cookie)) {
	t.Helper()
	pool := db.TestPool(t)
	t.Setenv(g.EVK_SessionHashKey.String(), strings.Repeat("h", 32))
	t.Setenv(g.EVK_SessionBlockKey.String(), strings.Repeat("b", 32))

	locales.LoadLocales()
	gin.SetMode(gin.TestMode)
	r = gin.New()
	renderer.ReplaceGinRenderer(r)
	r.Use(sessions.NewPostgreSessionStoreHandler(pool))
	// a 404 never reaches the store, so none is needed
	service = services.NewDefaultService(pool, mailer.LogMailer{}, nil, push.LogPusher{})
	initRoutes(r, handlers.NewDefaultHandler(service, events.NewHub()), service)

	// users get random emails and are left behind, like in the services tests
	const password = "correct horse battery"
	ginCtx, _ := gin.CreateTestContext(httptest.NewRecorder())
	signIn = func(name string) (pgtype.UUID, []*http.Cookie) {
		email := strings.ToLower(rand.Text()) + "@example.com"
		id, err := service.RegisterUser(
			ginCtx,
			dbqueries.InsertUserParams{
				Email:    email,
				Username: name,
				Password: password,
				Language: nil,
			},
		)
		if err != nil {
			t.Fatal(err)
		}
		form := url.Values{"email": {email}, "password": {password}}
		w := send(r, http.MethodPost, routes.Login, strings.NewReader(form.Encode()), nil)
		if len(w.Result().Cookies()) == 0 {
			t.Fatalf("login of %s set no session cookie, status %d", email, w.Code)
		}
		return *id, w.Result().Cookies()
	}
	return r, service, signIn
}

// TestHouseholdRoutesHideFromStrangers walks every route under /h/:householdID, so a route
// added later without the membership check fails here
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestHouseholdRoutesHideFromStrangers(t *testing.T) {
	r, service, signIn := newRouteTest(t)
	memberID, memberCookies := signIn("member")
	_, strangerCookies := signIn("stranger")
	householdID, err := service.CreateHousehold(t.Context(), memberID, "Flat", "")
	if err != nil {
		t.Fatal(err)
	}
	household := householdID.String()

	if w := send(
		r,
		http.MethodGet,
		routes.URL(routes.Household, household),
		nil,
		memberCookies,
	); w.Code == http.StatusNotFound {
		t.Fatal("member got 404 on their household home: " +
			"the test would pass with everything broken")
	}

	param := regexp.MustCompile(`:\w+`)
	prefix := routes.Household
	covered := 0
	for _, route := range r.Routes() {
		if !strings.HasPrefix(route.Path, prefix) {
			continue
		}
		covered++
		path := param.ReplaceAllStringFunc(route.Path, func(p string) string {
			if p == ":"+routes.ParamHouseholdID {
				return household
			}
			return randomUUID(t)
		})
		t.Run(route.Method+" "+route.Path, func(t *testing.T) {
			if w := send(
				r,
				route.Method,
				path,
				nil,
				strangerCookies,
			); w.Code != http.StatusNotFound {
				t.Errorf("stranger got %d, want 404", w.Code)
			}
		})
	}
	if covered == 0 {
		t.Fatalf("no route starts with %s", prefix)
	}
}

// TestDeletedHouseholdIsReadOnly refuses changes to a deleted household while its pages still show
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestDeletedHouseholdIsReadOnly(t *testing.T) {
	r, service, signIn := newRouteTest(t)
	ownerID, cookies := signIn("owner")
	householdID, err := service.CreateHousehold(t.Context(), ownerID, "Flat", "")
	if err != nil {
		t.Fatal(err)
	}
	m, err := service.GetMembership(t.Context(), householdID, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.DeleteHousehold(t.Context(), m, "Flat"); err != nil {
		t.Fatal(err)
	}
	base := routes.URL(routes.Household, householdID)

	if w := send(r, http.MethodGet, base, nil, cookies); w.Code != http.StatusOK {
		t.Errorf("GET of a deleted household got %d, want 200", w.Code)
	}
	form := url.Values{"name": {"Groceries"}}
	if w := send(
		r,
		http.MethodPost,
		routes.URL(routes.ShoppingLists, householdID),
		strings.NewReader(form.Encode()),
		cookies,
	); w.Code != http.StatusForbidden {
		t.Errorf("POST into a deleted household got %d, want 403", w.Code)
	}
	lists, err := service.GetHouseholdOverview(t.Context(), m)
	if err != nil || len(lists.ShoppingLists) != 0 {
		t.Fatalf("lists after the refused POST %+v, %v", lists.ShoppingLists, err)
	}
	// the user's own settings on that page still save
	settings := routes.URL(routes.HouseholdSettings, householdID)
	for route, form := range map[string]url.Values{
		routes.AccountUsername:   {"username": {"renamed"}},
		routes.AccountDataExport: {},
		// a wrong password stops it before anything changes
		routes.AccountDelete: {"current_password": {"wrong"}},
	} {
		if w := send(
			r,
			http.MethodPost,
			settings+route,
			strings.NewReader(form.Encode()),
			cookies,
		); w.Code == http.StatusForbidden {
			t.Errorf("POST %s in a deleted household was refused", route)
		}
	}
}

// send makes the request a same-origin browser would, so CrossOriginProtection lets it through
func send(
	r *gin.Engine,
	method, path string,
	body *strings.Reader,
	cookies []*http.Cookie,
) *httptest.ResponseRecorder {
	var req *http.Request
	if body != nil {
		req = httptest.NewRequest(method, path, body)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, path, http.NoBody)
	}
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	for _, c := range cookies {
		req.AddCookie(c)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}
