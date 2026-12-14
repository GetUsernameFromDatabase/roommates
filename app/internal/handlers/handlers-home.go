package handlers

import (
	"net/http"

	g "roommates/internal/config"
	"roommates/internal/models"
	"roommates/internal/routes"
	"roommates/internal/services"
	"roommates/web/pages"

	"github.com/gin-gonic/gin"
)

// PageHome lists the user's households, POST creates one
func (h *DefaultHandler) PageHome(ctx *gin.Context) {
	userID, err := sessionUserID(ctx)
	if err != nil {
		InternalError(ctx, err)
		return
	}

	//exhaustruct:ignore
	model := models.Household{Initial: true}
	if ctx.Request.Method == http.MethodPost {
		_ = ctx.ShouldBind(&model)
		if isValid, _ := model.IsValid(); isValid {
			householdID, err := h.service.CreateHousehold(
				ctx,
				userID,
				model.Name,
				ctx.PostForm("time_zone"),
			)
			if err != nil {
				InternalError(ctx, err)
				return
			}
			Redirect(ctx, routes.URL(routes.Household, householdID))
			return
		}
	}

	households, err := h.service.ListHouseholds(ctx, userID)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	user, err := h.service.GetUser(ctx, userID)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	RenderTempl(ctx, pages.Home(user.Username, user.EmailValidated, households, model))
}

// PageSettings is the user's picture and the appearance and notifications of this device,
// inside a household with its nav
func (h *DefaultHandler) PageSettings(ctx *gin.Context) {
	h.renderSettings(ctx, http.StatusOK, "")
}

// settingsPath is /settings, or the household's settings on a household route, with its nav
func settingsPath(ctx *gin.Context) (string, *pages.HouseholdNav) {
	if m, ok := ctx.Get(g.GinKeyMembership); ok {
		id := m.(services.Membership).HouseholdID
		return routes.URL(
			routes.HouseholdSettings,
			id,
		), &pages.HouseholdNav{
			HouseholdID: id,
			Section:     pages.SectionSettings,
		}
	}
	return routes.Settings, nil
}

// renderSettings shows the settings at /settings, or inside the household of the route
func (h *DefaultHandler) renderSettings(ctx *gin.Context, status int, errorMessage string) {
	path, nav := settingsPath(ctx)
	userID, err := sessionUserID(ctx)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	user, err := h.service.GetUser(ctx, userID)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	payment, err := h.service.GetPaymentDetails(ctx, userID)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	export, err := h.service.GetDataExportStatus(ctx, userID)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	var member *pages.SettingsMember
	if nav != nil {
		actor := membershipFromContext(ctx)
		household, err := h.service.GetHouseholdSettings(ctx, actor)
		if err != nil {
			InternalError(ctx, err)
			return
		}
		show, err := h.service.GetShowPaymentDetails(ctx, actor)
		if err != nil {
			InternalError(ctx, err)
			return
		}
		notifications, deviceOn, err := h.service.ListNotificationSettings(
			ctx,
			actor,
			g.GetCookie(ctx, g.CookiePushEndpoint),
		)
		if err != nil {
			InternalError(ctx, err)
			return
		}
		member = &pages.SettingsMember{
			Actor:         actor,
			Household:     household,
			ShowPayment:   show,
			Notifications: notifications,
			DeviceOn:      deviceOn,
		}
	}
	RenderTemplStatus(
		ctx,
		status,
		pages.Settings(
			h.service.PushPublicKey(),
			nav,
			path,
			user,
			errorMessage,
			payment,
			member,
			export,
		),
	)
}
