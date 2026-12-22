package timex_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

// TestPostgresDateAndTimestamptzRoundTrip validates native pgx/v5 DATE and TIMESTAMPTZ
// binding and scanning against a live PostgreSQL instance (without modifying any tables).
// Set TEST_DATABASE_URL to run it.
func TestPostgresDateAndTimestamptzRoundTrip(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping live PostgreSQL integration test")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("failed to connect to PostgreSQL: %v", err)
	}
	defer conn.Close(ctx)

	// 1. DATE round-trip: ChileDate("16/12/2026") MUST persist as DATE '2026-12-16' (never 2026-12-15).
	inDateTime, err := timex.ParseChileDate("16/12/2026")
	if err != nil {
		t.Fatalf("ParseChileDate failed: %v", err)
	}
	inDate := timex.NewChileDate(inDateTime)

	var isoDate string
	var outDate timex.ChileDate
	if err := conn.QueryRow(ctx, "SELECT to_char($1::date, 'YYYY-MM-DD'), $1::date", inDate).Scan(&isoDate, &outDate); err != nil {
		t.Fatalf("DATE round-trip query failed: %v", err)
	}
	if isoDate != "2026-12-16" {
		t.Fatalf("DATE shifted in PostgreSQL! expected 2026-12-16, got %s", isoDate)
	}
	if got := outDate.Format(timex.DateLayout); got != "16/12/2026" {
		t.Fatalf("scanned ChileDate mismatch: expected 16/12/2026, got %s", got)
	}

	// 2. TIMESTAMPTZ summer (-03:00 -> 15:00:00Z) and winter (-04:00 -> 16:00:00Z).
	cases := []struct {
		input   string
		wantUTC string
	}{
		{input: "16/12/2026 12:00:00", wantUTC: "2026-12-16T15:00:00Z"},
		{input: "15/07/2026 12:00:00", wantUTC: "2026-07-15T16:00:00Z"},
	}
	for _, tc := range cases {
		tVal, err := timex.ParseChileDateTime(tc.input)
		if err != nil {
			t.Fatalf("ParseChileDateTime(%q) failed: %v", tc.input, err)
		}
		inDT := timex.NewChileDateTime(tVal)

		var gotUTC string
		var outDT timex.ChileDateTime
		if err := conn.QueryRow(
			ctx,
			"SELECT to_char($1::timestamptz AT TIME ZONE 'UTC', 'YYYY-MM-DD\"T\"HH24:MI:SS\"Z\"'), $1::timestamptz",
			inDT,
		).Scan(&gotUTC, &outDT); err != nil {
			t.Fatalf("TIMESTAMPTZ round-trip query failed for %q: %v", tc.input, err)
		}
		if gotUTC != tc.wantUTC {
			t.Fatalf("TIMESTAMPTZ UTC mismatch for %q: expected %s, got %s", tc.input, tc.wantUTC, gotUTC)
		}
		if got := outDT.In(timex.ChileTZ).Format(timex.DateTimeLayout); got != tc.input {
			t.Fatalf("scanned ChileDateTime mismatch: expected %q, got %q", tc.input, got)
		}
	}
}
