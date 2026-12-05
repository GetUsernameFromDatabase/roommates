package db

import (
	"context"
	"os"
	"sync"
	"testing"

	g "roommates/internal/config"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	testPoolOnce sync.Once
	testPool     *pgxpool.Pool
	testPoolErr  error
	// held until the process exits, which releases the lock
	testLockConn *pgx.Conn
)

// TestPool is one pool per test binary on the database named in TEST_POSTGRES_DB,
// migrated to the latest version, so tests can run in parallel
//
// the lock is held until the process exits, so packages sharing
// TEST_POSTGRES_DB still run one at a time
func TestPool(tb testing.TB) *pgxpool.Pool {
	tb.Helper()
	testDB := os.Getenv("TEST_POSTGRES_DB")
	if testDB == "" {
		tb.Skip("TEST_POSTGRES_DB not set")
	}
	testPoolOnce.Do(func() {
		if testPoolErr = os.Setenv(g.EVK_DatabaseName.String(), testDB); testPoolErr != nil {
			return
		}
		// not tb.Context(), it is cancelled when the first test ends
		ctx := context.Background()
		testPool, testPoolErr = pgxpool.New(ctx, g.GetDatabaseURL())
		if testPoolErr != nil {
			return
		}
		testLockConn, testPoolErr = pgx.ConnectConfig(ctx, testPool.Config().ConnConfig)
		if testPoolErr != nil {
			return
		}
		_, testPoolErr = testLockConn.Exec(ctx, "SELECT pg_advisory_lock($1)", testDBLockKey)
		if testPoolErr != nil {
			return
		}
		MigrateToLatest(testPool)
	})
	if testPoolErr != nil {
		tb.Fatal(testPoolErr)
	}
	return testPool
}

// arbitrary, only has to be the same for every test using TEST_POSTGRES_DB
const testDBLockKey = 7_201_026

// LockTestDB makes tests of different packages that share TEST_POSTGRES_DB
// run one at a time (go test runs packages in parallel), the lock is
// released when t ends
//
// a connection outside the pool, pool.Close waits for acquired connections
// and a deferred pool.Close runs before t.Cleanup
func LockTestDB(t testing.TB, pool *pgxpool.Pool) {
	t.Helper()
	conn, err := pgx.ConnectConfig(t.Context(), pool.Config().ConnConfig)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(t.Context(), "SELECT pg_advisory_lock($1)", testDBLockKey); err != nil {
		t.Fatal(err)
	}
	// the lock belongs to the session, closing it releases the lock
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
}
