package services

import (
	"context"
	"slices"

	g "roommates/internal/config"
	"roommates/internal/db/dbqueries"
)

// NotificationSetting is whether a device gets push notifications of a kind (g.NotifyKinds)
// from a household
type NotificationSetting struct {
	Kind string
	On   bool
}

// ListNotificationSettings is every kind in g.NotifyKinds order for the device with endpoint,
// a kind is on unless the member muted it on that device
//
// deviceOn is false when endpoint is not a device of the actor, then every kind is off
func (s *DefaultService) ListNotificationSettings(
	ctx context.Context,
	actor Membership,
	endpoint string,
) (settings []NotificationSetting, deviceOn bool, err error) {
	deviceOn, err = s.isDeviceOf(ctx, actor, endpoint)
	if err != nil {
		return nil, false, err
	}
	var muted []string
	if deviceOn {
		muted, err = s.db.ListNotificationMutes(ctx, dbqueries.ListNotificationMutesParams{
			Endpoint: endpoint, HouseholdID: actor.HouseholdID, UserID: actor.UserID,
		})
		if err != nil {
			return nil, false, err
		}
	}
	settings = make([]NotificationSetting, 0, len(g.NotifyKinds))
	for _, k := range g.NotifyKinds {
		settings = append(settings, NotificationSetting{
			Kind: k,
			On:   deviceOn && !slices.Contains(muted, k),
		})
	}
	return settings, deviceOn, nil
}

// SetNotification turns a kind on or off for the device with endpoint in the household,
// g.ErrorNotFound for an unknown kind
//
// nothing is stored when endpoint is not a device of the actor
func (s *DefaultService) SetNotification(
	ctx context.Context,
	actor Membership,
	endpoint, kind string,
	on bool,
) error {
	if !slices.Contains(g.NotifyKinds, kind) {
		return g.ErrorNotFound
	}
	own, err := s.isDeviceOf(ctx, actor, endpoint)
	if err != nil || !own {
		return err
	}
	if on {
		return s.db.UnmuteNotification(ctx, dbqueries.UnmuteNotificationParams{
			Endpoint: endpoint, HouseholdID: actor.HouseholdID, UserID: actor.UserID, Kind: kind,
		})
	}
	return s.db.MuteNotification(ctx, dbqueries.MuteNotificationParams{
		Endpoint: endpoint, HouseholdID: actor.HouseholdID, UserID: actor.UserID, Kind: kind,
	})
}

// isDeviceOf is whether endpoint is a push subscription of the actor, it comes from a cookie
func (s *DefaultService) isDeviceOf(
	ctx context.Context,
	actor Membership,
	endpoint string,
) (bool, error) {
	if endpoint == "" {
		return false, nil
	}
	return s.db.IsPushDeviceOfUser(ctx, dbqueries.IsPushDeviceOfUserParams{
		Endpoint: endpoint, UserID: actor.UserID,
	})
}
