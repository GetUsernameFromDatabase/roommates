package handlers

import (
	"net/http"
	"time"

	g "roommates/internal/config"
	"roommates/internal/services"
	"roommates/web/pages"

	"github.com/gin-gonic/gin"
)

// PageActivity shows the newest activity, or with ?before=<[services.Cursor]> the rows after it,
// the "load more" button takes its rows from that page
func (h *DefaultHandler) PageActivity(ctx *gin.Context) {
	before, err := services.ParseCursor(ctx.Query("before"))
	if err != nil {
		RenderTemplStatus(ctx, http.StatusNotFound, pages.NotFound())
		return
	}
	actor := membershipFromContext(ctx)
	rows, loc, err := h.service.ListActivity(ctx, actor, before)
	if err != nil {
		InternalError(ctx, err)
		return
	}
	// the cursor's day, which the "Load more" swap adds to rather than naming it again;
	// a page opened on its own (new tab, no JS, live refetch) has no such day on screen
	var continues time.Time
	if before.At.Valid && GetHeader(ctx, g.HHK_HXTarget) == pages.ActivityMoreID {
		continues = before.At.Time.In(loc)
	}
	RenderTemplStatus(
		ctx,
		http.StatusOK,
		pages.ActivityPage(
			actor,
			rows,
			len(rows) == services.ActivityPageSize,
			loc,
			continues,
			time.Now().In(loc),
		),
	)
}
