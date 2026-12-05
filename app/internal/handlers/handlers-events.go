package handlers

import (
	"io"
	"time"

	g "roommates/internal/config"
	"roommates/internal/events"
	"roommates/internal/sessions"

	"github.com/gin-gonic/gin"
)

// eventsPing keeps idle streams open through proxies
const eventsPing = 25 * time.Second

// Events streams the topics of the household's changes as server-sent events,
// the data is always "1" since an event without data is not dispatched by browsers
//
// the stream ends when the user leaves or is removed from the household, or the session ends
func (h *DefaultHandler) Events(ctx *gin.Context) {
	actor := membershipFromContext(ctx)
	session := sessions.FromGinContext(ctx)
	topics, cancel := h.hub.Subscribe(actor.HouseholdID)
	defer cancel()

	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header(g.HHK_CacheControl.String(), "no-cache")
	ctx.Header("X-Accel-Buffering", "no")
	// a reconnected page catches up by itself, see live-resync.js
	ctx.Writer.Flush()
	ping := time.NewTicker(eventsPing)
	defer ping.Stop()

	ctx.Stream(func(w io.Writer) bool {
		select {
		case <-ctx.Request.Context().Done():
			return false
		case <-h.hub.Stopped():
			return false
		case <-ping.C:
			// a removed member gets no more events,
			// TopicPeople alone cannot be relied on to end the stream
			if _, err := h.service.GetMembership(ctx, actor.HouseholdID, actor.UserID); err != nil {
				return false
			}
			// signed out everywhere or by a password reset,
			// a stolen session stops hearing of changes
			if stored, err := session.Stored(ctx); err != nil || !stored {
				return false
			}
			_, err := io.WriteString(w, ": ping\n\n")
			return err == nil
		case t := <-topics:
			member := true
			if t == events.TopicPeople {
				_, err := h.service.GetMembership(ctx, actor.HouseholdID, actor.UserID)
				member = err == nil
			}
			// a removed user gets this last event too, so the page refetches and shows it is gone
			_, err := io.WriteString(w, "event: "+t+"\ndata: 1\n\n")
			return err == nil && member
		}
	})
}
