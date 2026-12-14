package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	g "roommates/internal/config"
	"roommates/internal/push"
	"roommates/internal/routes"
)

// the push endpoint cookie is only believed for a device of the signed in user: another user's
// endpoint changes nothing and the kinds come back off, the user's own endpoint saves the mute
//
//nolint:paralleltest // shared session state, see [newRouteTest]
func TestNotificationsIgnoreForeignDevice(t *testing.T) {
	r, service, signIn := newRouteTest(t)
	userID, cookies := signIn("member")
	strangerID, _ := signIn("stranger")
	householdID, err := service.CreateHousehold(t.Context(), userID, "Flat", "")
	if err != nil {
		t.Fatal(err)
	}
	actor, err := service.GetMembership(t.Context(), householdID, userID)
	if err != nil {
		t.Fatal(err)
	}
	const (
		ownEndpoint     = "https://fcm.googleapis.com/fcm/send/own"
		foreignEndpoint = "https://fcm.googleapis.com/fcm/send/foreign"
	)
	keys := push.Keys{P256dh: "BNcR", Auth: "tBHI"}
	own := push.Subscription{Endpoint: ownEndpoint, Keys: keys}
	if err := service.SubscribePush(t.Context(), userID, own, "en", ""); err != nil {
		t.Fatal(err)
	}
	foreign := push.Subscription{Endpoint: foreignEndpoint, Keys: keys}
	if err := service.SubscribePush(t.Context(), strangerID, foreign, "en", ""); err != nil {
		t.Fatal(err)
	}

	// mute chat on the device the cookie names, htmx answers with the kinds block
	post := func(endpoint string) string {
		form := url.Values{"kind": {g.NotifyChat}}
		req := httptest.NewRequest(
			http.MethodPost,
			routes.URL(routes.HouseholdNotifications, householdID),
			strings.NewReader(form.Encode()),
		)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Sec-Fetch-Site", "same-origin")
		req.Header.Set(g.HHK_HXRequest.String(), "true")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		req.Header.Add("Cookie", g.CookiePushEndpoint.String()+"="+url.QueryEscape(endpoint))
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("status %d", w.Code)
		}
		return w.Body.String()
	}
	chatOn := func(endpoint string) bool {
		list, _, err := service.ListNotificationSettings(t.Context(), actor, endpoint)
		if err != nil {
			t.Fatal(err)
		}
		for _, n := range list {
			if n.Kind == g.NotifyChat {
				return n.On
			}
		}
		return false
	}

	body := post(foreignEndpoint)
	if !strings.Contains(body, `data-device-on="false"`) || !strings.Contains(body, "disabled") {
		t.Error("the kinds of a foreign device are not off and disabled")
	}
	if strings.Contains(body, `role="status"`) {
		t.Error(`"saved" shown for a foreign device, nothing was saved`)
	}
	if !chatOn(ownEndpoint) {
		t.Fatal("a foreign endpoint muted the user's own device")
	}

	// without this the test would pass with the route broken
	body = post(ownEndpoint)
	if !strings.Contains(body, `data-device-on="true"`) || chatOn(ownEndpoint) {
		t.Error("the user's own device did not save the mute")
	}
	if !strings.Contains(body, `role="status"`) {
		t.Error(`no "saved" after a save`)
	}
}
