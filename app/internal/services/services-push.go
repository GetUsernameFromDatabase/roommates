package services

import (
	"context"
	"errors"
	"net/url"
	"slices"
	"strings"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
	"roommates/internal/locales"
	"roommates/internal/push"

	"github.com/jackc/pgx/v5/pgtype"
)

// the server POSTs to the endpoint a browser gives, only push services are allowed
// so it cannot be pointed at the internal network
var (
	pushHosts        = []string{"fcm.googleapis.com", "android.googleapis.com"}
	pushHostSuffixes = []string{
		".push.services.mozilla.com",
		".push.apple.com",
		".notify.windows.com",
	}
)

// pushPreviewLength is how much of a chat message a notification shows, the rest is in the chat
const pushPreviewLength = 80

// longest endpoint and key a subscription may have, a real one is far shorter
const (
	maxPushEndpoint = 2048
	maxPushKey      = 256
)

func validPushSubscription(sub push.Subscription) bool {
	u, err := url.Parse(sub.Endpoint)
	if err != nil || len(sub.Endpoint) > maxPushEndpoint || u.Scheme != "https" || u.User != nil ||
		u.Port() != "" {
		return false
	}
	host := u.Hostname()
	if !slices.Contains(pushHosts, host) &&
		!slices.ContainsFunc(
			pushHostSuffixes,
			func(s string) bool { return strings.HasSuffix(host, s) },
		) {
		return false
	}
	return sub.Keys.P256dh != "" && sub.Keys.Auth != "" && len(sub.Keys.P256dh) <= maxPushKey &&
		len(sub.Keys.Auth) <= maxPushKey
}

// PushPublicKey is the VAPID key browsers subscribe with, empty when pushes are not sent
func (s *DefaultService) PushPublicKey() string {
	return s.pusher.PublicKey()
}

// SubscribePush stores the browser's subscription for userID, notifications come in lang
//
// oldEndpoint is the subscription this one renews ("" for none): its mutes move to the new
// one and it is forgotten, only when it is a device of userID
func (s *DefaultService) SubscribePush(
	ctx context.Context,
	userID pgtype.UUID,
	sub push.Subscription,
	lang, oldEndpoint string,
) error {
	if !validPushSubscription(sub) || len(oldEndpoint) > maxPushEndpoint {
		return g.ErrorInvalidInput
	}
	return s.inTx(ctx, func(q *dbqueries.Queries) error {
		// a device given to another user must not keep the previous user's mutes
		err := q.DeleteNotificationMutesOfOtherUsers(
			ctx,
			dbqueries.DeleteNotificationMutesOfOtherUsersParams{
				Endpoint: sub.Endpoint, UserID: userID,
			},
		)
		if err != nil {
			return err
		}
		err = q.UpsertPushSubscription(ctx, dbqueries.UpsertPushSubscriptionParams{
			Endpoint: sub.Endpoint,
			UserID:   userID,
			P256dh:   sub.Keys.P256dh,
			Auth:     sub.Keys.Auth,
			Lang:     lang,
		})
		if err != nil || oldEndpoint == "" || oldEndpoint == sub.Endpoint {
			return err
		}
		err = q.MoveNotificationMutes(ctx, dbqueries.MoveNotificationMutesParams{
			NewEndpoint: sub.Endpoint, OldEndpoint: oldEndpoint, UserID: userID,
		})
		if err != nil {
			return err
		}
		return q.DeletePushSubscription(
			ctx,
			dbqueries.DeletePushSubscriptionParams{Endpoint: oldEndpoint, UserID: userID},
		)
	})
}

func (s *DefaultService) UnsubscribePush(
	ctx context.Context,
	userID pgtype.UUID,
	endpoint string,
) error {
	return s.db.DeletePushSubscription(
		ctx,
		dbqueries.DeletePushSubscriptionParams{Endpoint: endpoint, UserID: userID},
	)
}

// WaitPushes waits for the push notifications still being sent, call it after the server stopped
func (s *DefaultService) WaitPushes() {
	s.stoppingOnce.Do(func() { close(s.stopping) })
	s.pushing.Wait()
}

// notifyAsync sends build's message to every device of userIDs, in the language
// each device subscribed with, build gets the names of actor and their household
//
// it runs after the response so push services cannot slow it down, failures are only logged;
// users who turned kind (a g.Notify* value) off in the actor's household get nothing
func (s *DefaultService) notifyAsync(
	ctx context.Context,
	actor Membership,
	kind string,
	userIDs []pgtype.UUID,
	build func(ctx context.Context, userID pgtype.UUID, actorName, householdName string) push.Message,
) {
	if len(userIDs) == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	s.pushing.Go(func() {
		subs, err := s.db.ListPushSubscriptionsOfUsers(
			ctx,
			dbqueries.ListPushSubscriptionsOfUsersParams{
				UserIds:     userIDs,
				HouseholdID: actor.HouseholdID,
				Kind:        kind,
			},
		)
		if err != nil || len(subs) == 0 {
			if err != nil {
				log.Error().Err(err).Msg("could not list push subscriptions")
			}
			return
		}
		user, err := s.db.GetUser(ctx, actor.UserID)
		if err != nil {
			log.Error().Err(err).Msg("could not get user for push")
			return
		}
		household, err := s.db.GetHousehold(ctx, actor.HouseholdID)
		if err != nil {
			log.Error().Err(err).Msg("could not get household for push")
			return
		}
		for _, sub := range subs {
			msg := build(
				locales.WithLocale(ctx, sub.Lang),
				sub.UserID,
				user.Username,
				household.Name,
			)
			err := s.pusher.Send(
				ctx,
				push.Subscription{
					Endpoint: sub.Endpoint,
					Keys:     push.Keys{P256dh: sub.P256dh, Auth: sub.Auth},
				},
				msg,
			)
			if errors.Is(err, push.ErrGone) {
				err = s.db.DeleteGonePushSubscription(ctx, sub.Endpoint)
			}
			if err != nil {
				log.Error().
					Err(err).
					Str("endpoint", sub.Endpoint).
					Msg("could not send push notification")
			}
		}
	})
}

// pushPreview shortens a chat message to one line for a notification
func pushPreview(body string) string {
	body = strings.Join(strings.Fields(body), " ")
	r := []rune(body)
	if len(r) <= pushPreviewLength {
		return body
	}
	return string(r[:pushPreviewLength-1]) + "…"
}
