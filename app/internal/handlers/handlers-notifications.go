package handlers

import (
	"errors"
	"net/http"

	g "roommates/internal/config"
	"roommates/web/pages"

	"github.com/gin-gonic/gin"
)

// PageNotificationKinds renders only the kinds of push notification of this device in the
// household of the route, push.js reloads them when this device is switched on or off
func (h *DefaultHandler) PageNotificationKinds(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	settings, deviceOn, err := h.service.ListNotificationSettings(
		ctx,
		actor,
		g.GetCookie(ctx, g.CookiePushEndpoint),
	)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	RenderTempl(ctx, pages.NotificationKinds(&actor, settings, deviceOn))
}

// SetNotification turns one kind of push notification on or off (form kind, on=1) for this
// device (the push endpoint cookie) in the household of the route and swaps only the kinds
func (h *DefaultHandler) SetNotification(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	endpoint := g.GetCookie(ctx, g.CookiePushEndpoint)
	err := h.service.SetNotification(
		ctx,
		actor,
		endpoint,
		ctx.PostForm("kind"),
		ctx.PostForm("on") == "1",
	)
	if errors.Is(err, g.ErrorNotFound) {
		ctx.AbortWithStatus(http.StatusNotFound)
		return
	}
	if err != nil {
		InternalError(ctx, err)
		return
	}
	path, _ := settingsPath(ctx)
	if !IsRequestHTMX(ctx) {
		ctx.Redirect(http.StatusSeeOther, path)
		return
	}
	settings, deviceOn, err := h.service.ListNotificationSettings(ctx, actor, endpoint)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	// nothing was saved for a device that is not the actor's
	if !deviceOn {
		RenderTempl(ctx, pages.NotificationKinds(&actor, settings, deviceOn))
		return
	}
	RenderTempl(ctx, pages.NotificationKindsSaved(&actor, settings, deviceOn))
}
