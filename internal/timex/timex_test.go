package timex_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/educhile1/hackaton-uc-api/internal/timex"
)

func TestChileDateTimeRoundTripAndDST(t *testing.T) {
	// Summer (December) -> -03:00 (15:00:00Z)
	summer, err := timex.ParseChileDateTime("16/12/2026 12:00:00")
	if err != nil {
		t.Fatalf("unexpected error parsing summer datetime: %v", err)
	}
	if got := summer.UTC().Format(time.RFC3339); got != "2026-12-16T15:00:00Z" {
		t.Fatalf("expected 2026-12-16T15:00:00Z, got %s", got)
	}
	_, summerOff := summer.Zone()
	if summerOff != -3*3600 {
		t.Fatalf("expected summer offset -10800s, got %d", summerOff)
	}

	// Winter (July) -> -04:00 (16:00:00Z)
	winter, err := timex.ParseChileDateTime("15/07/2026 12:00:00")
	if err != nil {
		t.Fatalf("unexpected error parsing winter datetime: %v", err)
	}
	if got := winter.UTC().Format(time.RFC3339); got != "2026-07-15T16:00:00Z" {
		t.Fatalf("expected 2026-07-15T16:00:00Z, got %s", got)
	}
	_, winterOff := winter.Zone()
	if winterOff != -4*3600 {
		t.Fatalf("expected winter offset -14400s, got %d", winterOff)
	}

	// JSON round-trip + optional pointer + null
	type dto struct {
		At       timex.ChileDateTime  `json:"at"`
		Optional *timex.ChileDateTime `json:"optional"`
	}
	var parsed dto
	raw := []byte(`{"at":"16/12/2026 14:30:00","optional":null}`)
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if parsed.Optional != nil {
		t.Fatalf("expected optional to be nil, got %v", parsed.Optional)
	}
	out, err := json.Marshal(parsed)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if string(out) != string(raw) {
		t.Fatalf("expected %s, got %s", string(raw), string(out))
	}

	// Zero value marshals to null
	zeroOut, err := json.Marshal(timex.ChileDateTime{})
	if err != nil || string(zeroOut) != "null" {
		t.Fatalf("expected null for zero ChileDateTime, got %q (err=%v)", string(zeroOut), err)
	}
}

func TestChileDateRoundTripAndNoDayShift(t *testing.T) {
	// Non-inversion check: 05/12/2026 must be December 5, not May 12.
	d, err := timex.ParseChileDate("05/12/2026")
	if err != nil {
		t.Fatalf("unexpected error parsing date: %v", err)
	}
	if d.Year() != 2026 || d.Month() != time.December || d.Day() != 5 {
		t.Fatalf("date inverted: expected 2026-12-05, got %s", d.Format("2006-01-02"))
	}

	// Scanning UTC midnight must NEVER shift back to previous day in America/Santiago.
	var scanned timex.ChileDate
	utcMidnight := time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)
	if err := scanned.Scan(utcMidnight); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}
	b, err := json.Marshal(scanned)
	if err != nil {
		t.Fatalf("MarshalJSON failed: %v", err)
	}
	if string(b) != `"16/12/2026"` {
		t.Fatalf("day shift detected! expected \"16/12/2026\", got %s", string(b))
	}

	// pgtype.Date round-trip without day shift
	var pgScanned timex.ChileDate
	if err := pgScanned.ScanDate(pgtype.Date{Time: utcMidnight, Valid: true}); err != nil {
		t.Fatalf("ScanDate failed: %v", err)
	}
	bPG, _ := json.Marshal(pgScanned)
	if string(bPG) != `"16/12/2026"` {
		t.Fatalf("ScanDate day shift detected! expected \"16/12/2026\", got %s", string(bPG))
	}
	pgVal, err := pgScanned.DateValue()
	if err != nil || !pgVal.Valid {
		t.Fatalf("DateValue failed: val=%+v err=%v", pgVal, err)
	}
	if pgVal.Time.Format("2006-01-02") != "2026-12-16" {
		t.Fatalf("DateValue shifted day: got %s", pgVal.Time.Format("2006-01-02"))
	}

	// JSON round-trip with optional pointer & null
	type dto struct {
		Fecha    timex.ChileDate  `json:"fecha"`
		Optional *timex.ChileDate `json:"optional"`
	}
	var parsed dto
	raw := []byte(`{"fecha":"16/12/2026","optional":null}`)
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	out, err := json.Marshal(parsed)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}
	if string(out) != string(raw) {
		t.Fatalf("expected %s, got %s", string(raw), string(out))
	}
}

func TestStrictRejections(t *testing.T) {
	badDateTimes := []string{
		`""`,
		`"16/12/2026 14:30"`,           // missing seconds
		`"16/12/2026"`,                 // missing time
		`"16-12-2026 14:30:00"`,        // wrong separator
		`"2026-12-16"`,                 // ISO date
		`"2026-12-16T14:30:00-03:00"`,  // RFC3339
		`"2026-12-16 14:30:00"`,        // ISO-like
		`"16/12/2026 14:30:00-03:00"`,  // offset suffix
		`"16/12/2026 14:30:00Z"`,       // Z suffix
		`"31/02/2026 10:00:00"`,        // impossible date
		`"29/02/2026 10:00:00"`,        // non-leap year
		`"5/12/2026 9:05:00"`,          // missing leading zeros
		`"16/12/2026 02:30:00 PM"`,     // AM/PM forbidden
		`"16/12/2026 24:00:00"`,        // hour 24 forbidden
		`"16/12/26 14:30:00"`,          // 2-digit year
		`123456`,                       // non-string
	}
	for _, raw := range badDateTimes {
		var dt timex.ChileDateTime
		err := json.Unmarshal([]byte(raw), &dt)
		if !errors.Is(err, timex.ErrInvalidDateTime) {
			t.Errorf("ChileDateTime(%s): expected ErrInvalidDateTime, got %v", raw, err)
		}
	}

	badDates := []string{
		`""`,
		`"16/12/2026 00:00:00"`, // time appended
		`"16-12-2026"`,          // wrong separator
		`"2026-12-16"`,          // ISO date
		`"2026-12-16T14:30:00-03:00"`,
		`"31/02/2026"`, // impossible date
		`"29/02/2026"`, // non-leap year
		`"5/12/2026"`,  // missing leading zero
		`"16/12/26"`,   // 2-digit year
		`20261216`,     // non-string
	}
	for _, raw := range badDates {
		var d timex.ChileDate
		err := json.Unmarshal([]byte(raw), &d)
		if !errors.Is(err, timex.ErrInvalidDate) {
			t.Errorf("ChileDate(%s): expected ErrInvalidDate, got %v", raw, err)
		}
	}
}
