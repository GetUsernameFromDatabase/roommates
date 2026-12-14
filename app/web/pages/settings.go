package pages

import (
	"roommates/internal/services"

	"github.com/a-h/templ"
)

// SettingsMember is what the settings show only inside a household
type SettingsMember struct {
	Actor       services.Membership
	Household   services.HouseholdSettings
	ShowPayment bool
	// push kinds switched on or off in this household on this device
	Notifications []services.NotificationSetting
	// whether this device is subscribed to push, the kinds are off while it is not
	DeviceOn bool
}

var avatarCropScript = templ.NewOnceHandle()
