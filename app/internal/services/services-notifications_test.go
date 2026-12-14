package services

import (
	"errors"
	"slices"
	"testing"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/push"

	"github.com/jackc/pgx/v5/pgtype"
)

// notificationOn is whether the device gets the kind, and whether it is the actor's at all
func notificationOn(
	t *testing.T,
	s *DefaultService,
	m Membership,
	endpoint, kind string,
) (on, deviceOn bool) {
	t.Helper()
	list, deviceOn, err := s.ListNotificationSettings(t.Context(), m, endpoint)
	if err != nil || len(list) != len(g.NotifyKinds) {
		t.Fatalf("list: %v %v", list, err)
	}
	for i, n := range list {
		if n.Kind != g.NotifyKinds[i] {
			t.Fatalf("order: got %s at %d", n.Kind, i)
		}
		if n.Kind == kind {
			on = n.On
		}
	}
	return on, deviceOn
}

func mutedKinds(t *testing.T, s *DefaultService, m Membership, endpoint string) []string {
	t.Helper()
	rows, err := s.db.ListNotificationMutes(t.Context(), dbqueries.ListNotificationMutesParams{
		Endpoint: endpoint, HouseholdID: m.HouseholdID, UserID: m.UserID,
	})
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// pushEndpoints are the devices the notifications went to, in any order
func pushEndpoints(sent []sentPush) []string {
	out := make([]string, 0, len(sent))
	for _, p := range sent {
		out = append(out, p.endpoint)
	}
	slices.Sort(out)
	return out
}

func wantEndpoints(t *testing.T, step string, sent []sentPush, endpoints ...string) {
	t.Helper()
	slices.Sort(endpoints)
	if got := pushEndpoints(sent); !slices.Equal(got, endpoints) {
		t.Fatalf("%s: notifications went to %v, want %v", step, got, endpoints)
	}
}

func TestNotificationSettings(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	locales.LoadLocales()
	ctx := t.Context()
	ownerM, memberM, strangerM := newTestHousehold(t, s)
	deviceA := subscribeTestDevice(t, s, ownerM.UserID, "en")
	deviceB := subscribeTestDevice(t, s, ownerM.UserID, "en")
	strangerDevice := subscribeTestDevice(t, s, strangerM.UserID, "en")
	subscribeTestDevice(t, s, memberM.UserID, "en")

	if on, deviceOn := notificationOn(t, s, ownerM, deviceA, g.NotifyChat); !on || !deviceOn {
		t.Fatal("kinds are on by default on a device")
	}
	if err := s.SetNotification(ctx, ownerM, deviceA, "nope", false); !errors.Is(
		err,
		g.ErrorNotFound,
	) {
		t.Fatalf("unknown kind: %v", err)
	}

	// muting chat on one device stops the chat push to that device only
	if err := s.SetNotification(ctx, ownerM, deviceA, g.NotifyChat, false); err != nil {
		t.Fatal(err)
	}
	if on, _ := notificationOn(t, s, ownerM, deviceA, g.NotifyChat); on {
		t.Fatal("chat is on for the muted device")
	}
	if on, _ := notificationOn(t, s, ownerM, deviceB, g.NotifyChat); !on {
		t.Fatal("the mute leaked into the other device")
	}
	if on, _ := notificationOn(t, s, ownerM, deviceA, g.NotifyMoney); !on {
		t.Fatal("money is off too")
	}
	if err := s.PostMessage(ctx, memberM, "hi", pgtype.UUID{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	wantEndpoints(t, "muted chat", takePushes(s), deviceB)
	if _, err := s.CreateExpense(ctx, memberM, ExpenseInput{
		Title:      "Rent",
		Amount:     "10",
		Category:   "rent",
		IncurredOn: "2026-10-01",
		Custom:     false,
		Members: []pgtype.UUID{
			ownerM.UserID,
			memberM.UserID,
		},
		Shares: nil,
		ListID: pgtype.UUID{},
		ItemID: pgtype.UUID{},
	}); err != nil {
		t.Fatal(err)
	}
	wantEndpoints(t, "expense still arrives", takePushes(s), deviceA, deviceB)

	// another user's device, an unknown one and none are not the actor's: nothing is stored
	for _, endpoint := range []string{strangerDevice, "https://fcm.googleapis.com/x", ""} {
		if err := s.SetNotification(ctx, ownerM, endpoint, g.NotifyChat, false); err != nil {
			t.Fatal(err)
		}
		if on, deviceOn := notificationOn(t, s, ownerM, endpoint, g.NotifyMoney); on || deviceOn {
			t.Fatalf("device %q counts as the actor's", endpoint)
		}
		if got := mutedKinds(t, s, strangerM, strangerDevice); len(got) != 0 {
			t.Fatalf("mute of a device of another user: %v", got)
		}
	}

	// a mute is for one household
	otherID, err := s.CreateHousehold(ctx, ownerM.UserID, "Second", "")
	if err != nil {
		t.Fatal(err)
	}
	otherM := mustMembership(t, s, otherID, ownerM.UserID)
	if on, _ := notificationOn(t, s, otherM, deviceA, g.NotifyChat); !on {
		t.Fatal("the mute leaked into another household")
	}

	// on again deletes the row, and the push is back
	if err := s.SetNotification(ctx, ownerM, deviceA, g.NotifyChat, true); err != nil {
		t.Fatal(err)
	}
	if rows := mutedKinds(t, s, ownerM, deviceA); len(rows) != 0 {
		t.Fatalf("mute rows: %v", rows)
	}
	if err := s.PostMessage(ctx, memberM, "hi again", pgtype.UUID{}, nil, nil); err != nil {
		t.Fatal(err)
	}
	wantEndpoints(t, "chat back", takePushes(s), deviceA, deviceB)

	// a device that unsubscribed loses its mutes, subscribing again starts with every kind on
	if err := s.SetNotification(ctx, ownerM, deviceA, g.NotifyChat, false); err != nil {
		t.Fatal(err)
	}
	if err := s.UnsubscribePush(ctx, ownerM.UserID, deviceA); err != nil {
		t.Fatal(err)
	}
	if _, deviceOn := notificationOn(t, s, ownerM, deviceA, g.NotifyChat); deviceOn {
		t.Fatal("an unsubscribed device is on")
	}
	sub := push.Subscription{Endpoint: deviceA, Keys: push.Keys{P256dh: "BNcR", Auth: "tBHI"}}
	if err := s.SubscribePush(ctx, ownerM.UserID, sub, "en", ""); err != nil {
		t.Fatal(err)
	}
	if on, deviceOn := notificationOn(t, s, ownerM, deviceA, g.NotifyChat); !on || !deviceOn {
		t.Fatal("a new subscription keeps an old mute")
	}
}

func TestSubscribePushMovesDevice(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, _ := newTestHousehold(t, s)
	device := subscribeTestDevice(t, s, ownerM.UserID, "en")
	if err := s.SetNotification(ctx, ownerM, device, g.NotifyChat, false); err != nil {
		t.Fatal(err)
	}

	// the browser now belongs to the member: the owner's mutes do not follow it
	sub := push.Subscription{Endpoint: device, Keys: push.Keys{P256dh: "BNcR", Auth: "tBHI"}}
	if err := s.SubscribePush(ctx, memberM.UserID, sub, "en", ""); err != nil {
		t.Fatal(err)
	}
	if got := mutedKinds(t, s, ownerM, device); len(got) != 0 {
		t.Fatalf("owner's mutes stayed on the moved device: %v", got)
	}
	if on, deviceOn := notificationOn(t, s, memberM, device, g.NotifyChat); !on || !deviceOn {
		t.Fatal("the member does not get the moved device with every kind on")
	}
	if _, deviceOn := notificationOn(t, s, ownerM, device, g.NotifyChat); deviceOn {
		t.Fatal("the owner still has the moved device")
	}
}

func TestSubscribePushRenewal(t *testing.T) {
	t.Parallel()
	s := newTestService(t)
	ctx := t.Context()
	ownerM, memberM, _ := newTestHousehold(t, s)
	oldDevice := subscribeTestDevice(t, s, ownerM.UserID, "en")
	memberDevice := subscribeTestDevice(t, s, memberM.UserID, "en")
	for _, k := range []string{g.NotifyChat, g.NotifyMoney} {
		if err := s.SetNotification(ctx, ownerM, oldDevice, k, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetNotification(ctx, memberM, memberDevice, g.NotifyChat, false); err != nil {
		t.Fatal(err)
	}

	// naming another user's device as the renewed one changes nothing of theirs
	newDevice := "https://fcm.googleapis.com/fcm/send/renewed"
	sub := push.Subscription{Endpoint: newDevice, Keys: push.Keys{P256dh: "BNcR", Auth: "tBHI"}}
	if err := s.SubscribePush(ctx, ownerM.UserID, sub, "en", memberDevice); err != nil {
		t.Fatal(err)
	}
	if got := mutedKinds(t, s, memberM, memberDevice); !slices.Equal(got, []string{g.NotifyChat}) {
		t.Fatalf("another user's mutes: %v", got)
	}
	if _, deviceOn := notificationOn(t, s, memberM, memberDevice, g.NotifyChat); !deviceOn {
		t.Fatal("another user's device was removed")
	}
	if got := mutedKinds(t, s, ownerM, newDevice); len(got) != 0 {
		t.Fatalf("mutes taken from another user's device: %v", got)
	}

	// naming the user's own device moves its mutes and forgets it
	newDevice += "2"
	sub.Endpoint = newDevice
	if err := s.SubscribePush(ctx, ownerM.UserID, sub, "en", oldDevice); err != nil {
		t.Fatal(err)
	}
	got := mutedKinds(t, s, ownerM, newDevice)
	slices.Sort(got)
	if want := []string{g.NotifyChat, g.NotifyMoney}; !slices.Equal(got, want) {
		t.Fatalf("moved mutes: got %v, want %v", got, want)
	}
	if _, deviceOn := notificationOn(t, s, ownerM, oldDevice, g.NotifyChat); deviceOn {
		t.Fatal("the renewed subscription was kept")
	}
	if _, deviceOn := notificationOn(t, s, ownerM, newDevice, g.NotifyChat); !deviceOn {
		t.Fatal("the new subscription is missing")
	}
}
