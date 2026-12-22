package timex

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata" // Embed IANA tzdata so America/Santiago works in minimal/distroless containers.

	"github.com/jackc/pgx/v5/pgtype"
)

const (
	// TimezoneName is the official IANA timezone for continental Chile.
	TimezoneName = "America/Santiago"
	// DateLayout is the strict Chilean calendar date layout (DD/MM/YYYY).
	DateLayout = "02/01/2006"
	// DateTimeLayout is the strict Chilean 24-hour timestamp layout (DD/MM/YYYY HH:MM:SS).
	DateTimeLayout = "02/01/2006 15:04:05"
)

var (
	// ChileTZ is the loaded IANA *time.Location for America/Santiago (DST-aware: -03:00 summer / -04:00 winter).
	ChileTZ *time.Location

	dateRegex     = regexp.MustCompile(`^\d{2}/\d{2}/\d{4}$`)
	dateTimeRegex = regexp.MustCompile(`^\d{2}/\d{2}/\d{4} \d{2}:\d{2}:\d{2}$`)

	// ErrInvalidDate is returned whenever a DATE value violates strict DD/MM/YYYY format or is impossible.
	ErrInvalidDate = errors.New("formato de fecha inválido: use DD/MM/YYYY")
	// ErrInvalidDateTime is returned whenever a TIMESTAMPTZ value violates strict DD/MM/YYYY HH:MM:SS (24h) format or is impossible.
	ErrInvalidDateTime = errors.New("formato de fecha y hora inválido: use DD/MM/YYYY HH:MM:SS (24 horas, America/Santiago)")
)

func init() {
	loc, err := time.LoadLocation(TimezoneName)
	if err != nil {
		panic(fmt.Sprintf("timex: failed to load IANA timezone %q: %v", TimezoneName, err))
	}
	ChileTZ = loc
}

// ParseChileDate strictly parses a calendar date in DD/MM/YYYY format (zero-padded, no time, no offset).
// It constructs the resulting time.Time at 00:00:00 in ChileTZ without UTC day-shifting.
func ParseChileDate(s string) (time.Time, error) {
	if !dateRegex.MatchString(s) {
		return time.Time{}, ErrInvalidDate
	}
	t, err := time.ParseInLocation(DateLayout, s, ChileTZ)
	if err != nil {
		return time.Time{}, ErrInvalidDate
	}
	if t.Format(DateLayout) != s {
		return time.Time{}, ErrInvalidDate
	}
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, ChileTZ), nil
}

// ParseChileDateTime strictly parses a 24-hour date-time in DD/MM/YYYY HH:MM:SS format
// interpreted in America/Santiago (ChileTZ). Seconds are mandatory; no AM/PM, hyphens, ISO,
// or offset suffixes are accepted.
//
// DST behavior in America/Santiago with time.ParseInLocation:
//   - Spring-forward (nonexistent local hour, e.g. 00:00–00:59 when clocks jump to 01:00):
//     time.ParseInLocation normalizes it to another hour, so the strict round-trip check
//     t.Format(DateTimeLayout) == s rejects it with ErrInvalidDateTime.
//   - Fall-back (ambiguous repeated local hour, e.g. 23:00–23:59 when clocks fall back):
//     time.ParseInLocation resolves it to the earlier (summer, -03:00) occurrence.
func ParseChileDateTime(s string) (time.Time, error) {
	if !dateTimeRegex.MatchString(s) {
		return time.Time{}, ErrInvalidDateTime
	}
	t, err := time.ParseInLocation(DateTimeLayout, s, ChileTZ)
	if err != nil {
		return time.Time{}, ErrInvalidDateTime
	}
	if t.Format(DateTimeLayout) != s {
		return time.Time{}, ErrInvalidDateTime
	}
	return t.In(ChileTZ), nil
}

// ChileDateTime wraps time.Time for HTTP/DB fields backed by PostgreSQL TIMESTAMPTZ.
// JSON wire format is strictly "DD/MM/YYYY HH:MM:SS" in America/Santiago (24h, seconds required).
type ChileDateTime struct {
	time.Time
}

// NewChileDateTime wraps a time.Time normalized to America/Santiago.
func NewChileDateTime(t time.Time) ChileDateTime {
	if t.IsZero() {
		return ChileDateTime{}
	}
	return ChileDateTime{Time: t.In(ChileTZ)}
}

// MarshalJSON serializes as "DD/MM/YYYY HH:MM:SS" in America/Santiago (or null if zero).
func (c ChileDateTime) MarshalJSON() ([]byte, error) {
	if c.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(c.Time.In(ChileTZ).Format(DateTimeLayout))
}

// UnmarshalJSON accepts null or a strict "DD/MM/YYYY HH:MM:SS" string.
func (c *ChileDateTime) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if bytes.Equal(trimmed, []byte("null")) {
		c.Time = time.Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return ErrInvalidDateTime
	}
	t, err := ParseChileDateTime(s)
	if err != nil {
		return err
	}
	c.Time = t
	return nil
}

// UnmarshalText implements encoding.TextUnmarshaler for query/param binding.
func (c *ChileDateTime) UnmarshalText(b []byte) error {
	t, err := ParseChileDateTime(string(b))
	if err != nil {
		return err
	}
	c.Time = t
	return nil
}

// UnmarshalParam implements parameter binding interfaces used by Go HTTP frameworks.
func (c *ChileDateTime) UnmarshalParam(param string) error {
	return c.UnmarshalText([]byte(param))
}

// Scan implements sql.Scanner for TIMESTAMPTZ columns.
func (c *ChileDateTime) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		c.Time = time.Time{}
		return nil
	case time.Time:
		c.Time = v.In(ChileTZ)
		return nil
	case pgtype.Timestamptz:
		return c.ScanTimestamptz(v)
	case string:
		return c.scanText(v)
	case []byte:
		return c.scanText(string(v))
	default:
		return fmt.Errorf("timex: unsupported Scan source type %T for ChileDateTime", src)
	}
}

func (c *ChileDateTime) scanText(s string) error {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		c.Time = time.Time{}
		return nil
	}
	if t, err := ParseChileDateTime(trimmed); err == nil {
		c.Time = t
		return nil
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999-07:00",
		"2006-01-02 15:04:05.999999-07",
		"2006-01-02 15:04:05-07:00",
		"2006-01-02 15:04:05-07",
	} {
		if t, err := time.Parse(layout, trimmed); err == nil {
			c.Time = t.In(ChileTZ)
			return nil
		}
	}
	return ErrInvalidDateTime
}

// Value implements driver.Valuer returning a time.Time in America/Santiago.
func (c ChileDateTime) Value() (driver.Value, error) {
	if c.Time.IsZero() {
		return nil, nil
	}
	return c.Time.In(ChileTZ), nil
}

// ScanTimestamptz implements pgtype.TimestamptzScanner for pgx/v5 native decoding.
func (c *ChileDateTime) ScanTimestamptz(v pgtype.Timestamptz) error {
	if !v.Valid {
		c.Time = time.Time{}
		return nil
	}
	if v.InfinityModifier != pgtype.Finite {
		return errors.New("timex: non-finite timestamptz is not supported")
	}
	c.Time = v.Time.In(ChileTZ)
	return nil
}

// TimestamptzValue implements pgtype.TimestamptzValuer for pgx/v5 native encoding.
func (c ChileDateTime) TimestamptzValue() (pgtype.Timestamptz, error) {
	if c.Time.IsZero() {
		return pgtype.Timestamptz{Valid: false}, nil
	}
	return pgtype.Timestamptz{
		Time:  c.Time.In(ChileTZ),
		Valid: true,
	}, nil
}

// ChileDate wraps time.Time for HTTP/DB fields backed by PostgreSQL DATE.
// JSON wire format is strictly "DD/MM/YYYY" without time or offset.
type ChileDate struct {
	time.Time
}

// NewChileDate constructs a ChileDate using only calendar Year/Month/Day in ChileTZ.
// It deliberately avoids t.In(ChileTZ) so UTC midnight (e.g. 2026-12-16 00:00:00 UTC)
// never shifts backwards to the previous calendar day.
func NewChileDate(t time.Time) ChileDate {
	if t.IsZero() {
		return ChileDate{}
	}
	return ChileDate{Time: time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, ChileTZ)}
}

// MarshalJSON serializes strictly as "DD/MM/YYYY" (or null if zero).
func (c ChileDate) MarshalJSON() ([]byte, error) {
	if c.Time.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(c.Time.Format(DateLayout))
}

// UnmarshalJSON accepts null or a strict "DD/MM/YYYY" string without time or offset.
func (c *ChileDate) UnmarshalJSON(b []byte) error {
	trimmed := bytes.TrimSpace(b)
	if bytes.Equal(trimmed, []byte("null")) {
		c.Time = time.Time{}
		return nil
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err != nil {
		return ErrInvalidDate
	}
	t, err := ParseChileDate(s)
	if err != nil {
		return err
	}
	c.Time = t
	return nil
}

// UnmarshalText implements encoding.TextUnmarshaler for query/param binding.
func (c *ChileDate) UnmarshalText(b []byte) error {
	t, err := ParseChileDate(string(b))
	if err != nil {
		return err
	}
	c.Time = t
	return nil
}

// UnmarshalParam implements parameter binding interfaces used by Go HTTP frameworks.
func (c *ChileDate) UnmarshalParam(param string) error {
	return c.UnmarshalText([]byte(param))
}

// Scan implements sql.Scanner for DATE columns without UTC-to-Chile day shifting.
func (c *ChileDate) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		c.Time = time.Time{}
		return nil
	case time.Time:
		*c = NewChileDate(v)
		return nil
	case pgtype.Date:
		return c.ScanDate(v)
	case string:
		return c.scanText(v)
	case []byte:
		return c.scanText(string(v))
	default:
		return fmt.Errorf("timex: unsupported Scan source type %T for ChileDate", src)
	}
}

func (c *ChileDate) scanText(s string) error {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		c.Time = time.Time{}
		return nil
	}
	if t, err := ParseChileDate(trimmed); err == nil {
		c.Time = t
		return nil
	}
	if t, err := time.Parse("2006-01-02", trimmed); err == nil {
		*c = NewChileDate(t)
		return nil
	}
	return ErrInvalidDate
}

// Value implements driver.Valuer emitting a calendar date at 00:00:00 UTC so PostgreSQL DATE
// stores the exact calendar day without timezone shifting.
func (c ChileDate) Value() (driver.Value, error) {
	if c.Time.IsZero() {
		return nil, nil
	}
	return time.Date(c.Time.Year(), c.Time.Month(), c.Time.Day(), 0, 0, 0, 0, time.UTC), nil
}

// ScanDate implements pgtype.DateScanner for pgx/v5 native DATE decoding without day shifting.
func (c *ChileDate) ScanDate(v pgtype.Date) error {
	if !v.Valid {
		c.Time = time.Time{}
		return nil
	}
	if v.InfinityModifier != pgtype.Finite {
		return errors.New("timex: non-finite date is not supported")
	}
	*c = NewChileDate(v.Time)
	return nil
}

// DateValue implements pgtype.DateValuer for pgx/v5 native DATE encoding without day shifting.
func (c ChileDate) DateValue() (pgtype.Date, error) {
	if c.Time.IsZero() {
		return pgtype.Date{Valid: false}, nil
	}
	return pgtype.Date{
		Time:  time.Date(c.Time.Year(), c.Time.Month(), c.Time.Day(), 0, 0, 0, 0, time.UTC),
		Valid: true,
	}, nil
}
