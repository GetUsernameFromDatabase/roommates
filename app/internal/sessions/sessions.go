// Package sessions makes handling sessions easier
// https://github.com/gin-contrib/sessions
package sessions

//lint:file-ignore ST1003 goal is to ignore underscore issues

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"time"

	g "roommates/internal/config"
	"roommates/internal/logger"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/postgres"
	"github.com/gin-gonic/gin"
	gorillasessions "github.com/gorilla/sessions"
	"github.com/jackc/pgx/v5/pgxpool"
	pgxstdlib "github.com/jackc/pgx/v5/stdlib"
)

var log = logger.Main.With().Str("package", "sessions").Logger()

const SessionNamePostgreSQL = "session"

// https://gin-gonic.com/en/docs/middleware/session-management/#session-options
//
//exhaustruct:ignore
var sessionOptions = sessions.Options{
	Path:     "/",
	MaxAge:   604800, // 1 week
	HttpOnly: true,
	Secure:   true,
	SameSite: http.SameSiteStrictMode,
}

// set by [NewPostgreSessionStoreHandler], same db as the session store
var sessionDB *sql.DB

const KeyUserID = "user_id"

// KeyRefreshedAt holds the unix seconds of the last [Session.Refresh] (or [Session.Login])
const KeyRefreshedAt = "refreshed_at"

// sessionRefreshEvery keeps a session save to once a day, not one write per request
const sessionRefreshEvery = 24 * time.Hour

// -----------------------------------------------------------------------------

// SessionInfo values all [Session] should have; the username and email are read from the
// database, a copy here would go stale on the user's other devices when they change
//
//exhaustruct:enforce
type SessionInfo struct {
	UserID string
}

type Session struct {
	// exposing [sessions.Session]
	Session sessions.Session
	SessionInfo
	// will also be used to check if is logged in
	isSessionInfoValid bool
}

// FromGinContext gets [Session] from [gin.Context]
//

func FromGinContext(ctx *gin.Context) Session {
	s := sessions.Default(ctx)
	str := func(key string) string { v, _ := s.Get(key).(string); return v }

	sessionInfo := SessionInfo{UserID: str(KeyUserID)}

	return Session{
		Session:            s,
		SessionInfo:        sessionInfo,
		isSessionInfoValid: sessionInfo.UserID != "",
	}
}

// Login stores sessionInfo under a new session id, so an id that existed
// before signing in (possibly planted by someone else) never becomes authenticated
func (s *Session) Login(sessionInfo SessionInfo) {
	if sessionInfo.UserID == "" {
		panic("session login without a user id")
	}
	s.regenerateID()
	s.SessionInfo = sessionInfo
	s.isSessionInfoValid = true
	s.Session.Set(KeyUserID, sessionInfo.UserID)
	s.Session.Set(KeyRefreshedAt, time.Now().Unix())
	s.Save()
	// the row is found by user when a password reset signs the user out everywhere
	gs := s.Session.(gorillaSessionGetter).Session()
	res, err := sessionDB.ExecContext(
		context.Background(),
		"UPDATE http_sessions SET user_id = $1 WHERE key = $2",
		sessionInfo.UserID,
		gs.ID,
	)
	if err != nil {
		panic(err)
	}
	// a session without user_id would outlive a password reset
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		panic(fmt.Sprintf("session row not tagged with its user: %d rows, %v", n, err))
	}
}

// Refresh saves a signed-in session at most once a day, which moves expires_on in http_sessions
// and the cookie MaxAge a week ahead of the last activity; pgstore saves an existing session
// with a plain UPDATE, so a row deleted by sign-out everywhere never comes back
func (s *Session) Refresh() {
	if !s.IsLoggedIn() {
		return
	}
	v, _ := s.Session.Get(KeyRefreshedAt).(int64)
	if time.Since(time.Unix(v, 0)) < sessionRefreshEvery {
		return
	}
	s.Session.Set(KeyRefreshedAt, time.Now().Unix())
	s.Save()
}

// Stored reports whether the session is still in the store, sign-out everywhere, a password
// reset and deleting the account remove it; for requests that outlive their check, like streams
func (s *Session) Stored(ctx context.Context) (bool, error) {
	gs := s.Session.(gorillaSessionGetter).Session()
	var ok bool
	err := sessionDB.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM http_sessions WHERE key = $1 AND expires_on > now())", gs.ID).
		Scan(&ok)
	return ok, err
}

// Save is wrapper of [sessions.Session.Save] | [sessions.Session].Save
//
//	the latter is if vscode "editor.links"==true
//
// panics on it's err (intended)
func (s *Session) Save() {
	err := s.Session.Save()
	if err != nil {
		panic(err)
	}
}

func (s *Session) IsLoggedIn() bool {
	return s.isSessionInfoValid
}

// Logout deletes the session from the database and expires its cookie
func (s *Session) Logout() {
	s.Session.Clear()
	expired := sessionOptions
	expired.MaxAge = -1
	s.Session.Options(expired)
	s.Save()
	s.SessionInfo = SessionInfo{UserID: ""}
	s.isSessionInfoValid = false
}

// the gin-contrib session wrapper does not expose the gorilla session in its interface
type gorillaSessionGetter interface {
	Session() *gorillasessions.Session
}

// deletes the stored session (if any) and makes the next [Session.Save]
// create a new row with a new id, see pgstore Save
func (s *Session) regenerateID() {
	getter, ok := s.Session.(gorillaSessionGetter)
	if !ok {
		panic("session does not expose gorilla session, cannot regenerate id")
	}
	gs := getter.Session()
	if gs.ID != "" {
		// same query as pgstore destroy
		_, err := sessionDB.ExecContext(
			context.Background(),
			"DELETE FROM http_sessions WHERE key = $1",
			gs.ID,
		)
		if err != nil {
			panic(err)
		}
	}
	s.Session.Clear()
	gs.ID = ""
	gs.IsNew = true
}

// -----------------------------------------------------------------------------

// how often expired rows are deleted from http_sessions
const expiredSessionCleanupInterval = time.Hour

// promoted from the [pgstore.PGStore] that the gin-contrib postgres store embeds
//
// [pgstore.PGStore]: https://pkg.go.dev/github.com/antonlindstrom/pgstore#PGStore.Cleanup
type sessionCleaner interface {
	Cleanup(interval time.Duration) (chan<- struct{}, <-chan struct{})
}

// pgstore only deletes a session row on logout, rows of sessions that
// simply expired stay until the cleanup removes them
//
// runs for the lifetime of the app, so the stop channels are not kept;
// errors are logged through the standard log (see [logger.InitLogger])
func startExpiredSessionCleanup(store postgres.Store) {
	cleaner, ok := store.(sessionCleaner)
	if !ok {
		log.Fatal().Msg("session store has no Cleanup, expired sessions would never be deleted")
	}
	cleaner.Cleanup(expiredSessionCleanupInterval)
}

// NewPostgreSessionStoreHandler https://gin-gonic.com/en/docs/middleware/session-management/#_top
func NewPostgreSessionStoreHandler(dbpool *pgxpool.Pool) gin.HandlerFunc {
	// https://github.com/jackc/pgx/issues/1065#issuecomment-2991745812
	sessionDB = sql.OpenDB(pgxstdlib.GetPoolConnector(dbpool))
	// idle sql connections stay borrowed from dbpool, and dbpool.Close waits for them forever
	sessionDB.SetMaxIdleConns(0)

	pairs, err := g.GetSessionKeyPairs()
	if err != nil {
		log.Warn().Err(err).Str("status", "ignored").Msg("error with previous pair")
	}
	// https://github.com/antonlindstrom/pgstore/blob/master/examples/sessions.go#L14
	pgStore, err := postgres.NewStore(sessionDB, pairs...)
	if err != nil {
		log.Fatal().Err(err).Msg("error initializing postgres session store")
	}

	pgStore.Options(sessionOptions)
	startExpiredSessionCleanup(pgStore)

	// https://github.com/gin-contrib/sessions#postgresql
	return sessions.Sessions(SessionNamePostgreSQL, pgStore)
}
