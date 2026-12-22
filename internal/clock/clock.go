package clock

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata" // Embed IANA tzdata so America/Santiago works in minimal/distroless containers.
)

const (
	// DefaultTimezone is the official IANA timezone for continental Chile.
	DefaultTimezone = "America/Santiago"
	// DefaultReferenceTimeRFC3339 is the fixed business reference clock (Norma Técnica N°231).
	DefaultReferenceTimeRFC3339 = "2026-12-16T12:00:00-03:00"
)

var staticOffsetPattern = regexp.MustCompile(`^(?:UTC|GMT)?[+-]\d{1,2}(?::?\d{2})?$`)

// DualClock enforces separation between:
//  1. ReferenceTime(): fixed business clock for agenda cutoff, R2 (60m), and R7 (90d).
//  2. Now() / LeaseUntil(): real wall clock in America/Santiago for audit timestamps and 2m leases.
type DualClock struct {
	loc           *time.Location
	referenceTime time.Time
}

// LoadIANALocation loads a named IANA timezone and rejects static numeric offsets like "-03:00".
func LoadIANALocation(tz string) (*time.Location, error) {
	trimmed := strings.TrimSpace(tz)
	if trimmed == "" {
		return nil, errors.New("timezone must not be empty")
	}
	if staticOffsetPattern.MatchString(strings.ToUpper(trimmed)) {
		return nil, fmt.Errorf("static offset %q is forbidden; use an IANA timezone such as %q", trimmed, DefaultTimezone)
	}
	if !strings.Contains(trimmed, "/") && !strings.EqualFold(trimmed, "UTC") {
		return nil, fmt.Errorf("invalid IANA timezone %q", trimmed)
	}
	loc, err := time.LoadLocation(trimmed)
	if err != nil {
		return nil, fmt.Errorf("failed to load IANA timezone %q: %w", trimmed, err)
	}
	return loc, nil
}

// New constructs a validated DualClock from an IANA timezone and an RFC3339 reference timestamp.
func New(tz, referenceTimeRFC3339 string) (*DualClock, error) {
	loc, err := LoadIANALocation(tz)
	if err != nil {
		return nil, err
	}
	refRaw := strings.TrimSpace(referenceTimeRFC3339)
	if refRaw == "" {
		return nil, errors.New("APP_REFERENCE_TIME must not be empty")
	}
	ref, err := time.Parse(time.RFC3339, refRaw)
	if err != nil {
		return nil, fmt.Errorf("invalid APP_REFERENCE_TIME %q (expected RFC3339 with offset): %w", refRaw, err)
	}
	return &DualClock{
		loc:           loc,
		referenceTime: ref.In(loc),
	}, nil
}

// Location returns the configured IANA *time.Location.
func (c *DualClock) Location() *time.Location { return c.loc }

// Timezone returns the IANA timezone name (e.g. "America/Santiago").
func (c *DualClock) Timezone() string { return c.loc.String() }

// ReferenceTime returns the fixed business reference clock (never replaced by time.Now()).
func (c *DualClock) ReferenceTime() time.Time { return c.referenceTime }

// Now returns the real current wall-clock time in America/Santiago (for audit & logical leases).
func (c *DualClock) Now() time.Time { return time.Now().In(c.loc) }

// LeaseUntil computes a real-clock expiration timestamp in America/Santiago (e.g. 2-minute lock lease).
func (c *DualClock) LeaseUntil(d time.Duration) time.Time { return c.Now().Add(d) }

// ParseChileLocal parses naive CSV agenda timestamps (e.g. "2026-12-16 14:00") explicitly
// in the configured IANA location (never UTC), or converts RFC3339 timestamps to c.loc.
func (c *DualClock) ParseChileLocal(raw string) (time.Time, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Time{}, errors.New("timestamp must not be empty")
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.In(c.loc), nil
	}
	for _, layout := range []string{
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
		"2006-01-02T15:04:05",
		"2006-01-02T15:04",
		"02/01/2006 15:04:05",
		"02/01/2006 15:04",
		"02-01-2006 15:04:05",
		"02-01-2006 15:04",
		"02/01/2006",
	} {
		if t, err := time.ParseInLocation(layout, s, c.loc); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse timestamp %q in timezone %s", raw, c.loc.String())
}
