package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	g "roommates/internal/config"
	"roommates/internal/routes"
	"roommates/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgtype"
)

func TestChatView(t *testing.T) {
	t.Parallel()
	actor := services.Membership{
		HouseholdID: pgtype.UUID{
			Bytes: [16]byte{1},
			Valid: true,
		},
		UserID:             pgtype.UUID{},
		Role:               "",
		Currency:           "",
		UnreadMessages:     0,
		PendingSettlements: 0,
		DeletedAt:          pgtype.Timestamptz{},
	}
	chat := "https://localhost" + routes.URL(routes.Chat, actor.HouseholdID)
	older := services.Cursor{
		At: pgtype.Timestamptz{
			Time:             time.UnixMicro(1_700_000_000_000_000).UTC(),
			InfinityModifier: pgtype.Finite,
			Valid:            true,
		},
		ID: pgtype.UUID{Bytes: [16]byte{2}, Valid: true},
	}
	cases := []struct {
		name, current, search string
		before                services.Cursor
	}{
		{
			"search and older page kept",
			chat + "?before=" + older.String() + "&search=" + url.QueryEscape("rent day"),
			"rent day",
			older,
		},
		{"newest page", chat, "", services.Cursor{}},
		{
			"bad cursor is the newest page",
			chat + "?before=x&search=rent",
			"rent",
			services.Cursor{},
		},
		{
			"another page",
			"https://localhost" + routes.URL(routes.Notes, actor.HouseholdID) + "?search=rent",
			"",
			services.Cursor{},
		},
		{"no header", "", "", services.Cursor{}},
	}
	for _, c := range cases {
		ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
		ctx.Request = httptest.NewRequest(http.MethodPost, "/", nil)
		ctx.Request.Header.Set(g.HHK_HXCurrentURL.String(), c.current)
		before, search := chatView(ctx, actor)
		if search != c.search || before.String() != c.before.String() ||
			before.At.Valid != c.before.At.Valid {
			t.Errorf("%s: got %q %q", c.name, before.String(), search)
		}
	}
}
