package router_test

import (
	"context"
	"testing"
	"time"

	"golf-maintenance/backend/internal/db"
)

// The database's own clock. Times the database stamps, such as when a mark was made, are compared
// with this and never with the computer's clock, since the two can disagree by a little.
func databaseNow(t *testing.T) time.Time {
	t.Helper()
	var now time.Time
	if err := db.Pool.QueryRow(context.Background(), `SELECT now()`).Scan(&now); err != nil {
		t.Fatalf("could not read the database's clock: %v", err)
	}
	return now
}
