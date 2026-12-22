package clock_test

import (
	"testing"
	"time"

	"github.com/educhile1/hackaton-uc-api/internal/clock"
)

func TestAmericaSantiagoDST(t *testing.T) {
	c, err := clock.New(clock.DefaultTimezone, clock.DefaultReferenceTimeRFC3339)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Summer (December) -> -03 (-10800s)
	summer, err := c.ParseChileLocal("2026-12-16 14:00")
	if err != nil {
		t.Fatalf("ParseChileLocal summer failed: %v", err)
	}
	_, summerOffset := summer.Zone()
	if summerOffset != -3*3600 {
		t.Fatalf("expected summer offset -10800s (-03), got %ds (%s)", summerOffset, summer.Format(time.RFC3339))
	}
	if got := summer.Format(time.RFC3339); got != "2026-12-16T14:00:00-03:00" {
		t.Fatalf("expected 2026-12-16T14:00:00-03:00, got %s", got)
	}

	// Winter (July) -> -04 (-14400s)
	winter, err := c.ParseChileLocal("2026-07-15 09:00")
	if err != nil {
		t.Fatalf("ParseChileLocal winter failed: %v", err)
	}
	_, winterOffset := winter.Zone()
	if winterOffset != -4*3600 {
		t.Fatalf("expected winter offset -14400s (-04), got %ds (%s)", winterOffset, winter.Format(time.RFC3339))
	}
	if got := winter.Format(time.RFC3339); got != "2026-07-15T09:00:00-04:00" {
		t.Fatalf("expected 2026-07-15T09:00:00-04:00, got %s", got)
	}

	// Chilean DD/MM/YYYY format (summer -03 and winter -04)
	summerDMY, err := c.ParseChileLocal("16/12/2026 14:30")
	if err != nil {
		t.Fatalf("ParseChileLocal summer DMY failed: %v", err)
	}
	if got := summerDMY.Format(time.RFC3339); got != "2026-12-16T14:30:00-03:00" {
		t.Fatalf("expected 2026-12-16T14:30:00-03:00, got %s", got)
	}

	winterDMY, err := c.ParseChileLocal("15/07/2026 09:00")
	if err != nil {
		t.Fatalf("ParseChileLocal winter DMY failed: %v", err)
	}
	if got := winterDMY.Format(time.RFC3339); got != "2026-07-15T09:00:00-04:00" {
		t.Fatalf("expected 2026-07-15T09:00:00-04:00, got %s", got)
	}
}

func TestRejectStaticOffsets(t *testing.T) {
	for _, bad := range []string{"-03:00", "+00:00", "GMT-3", "-0400", ""} {
		if _, err := clock.LoadIANALocation(bad); err == nil {
			t.Fatalf("expected static/empty timezone %q to be rejected", bad)
		}
	}
}

func TestDualClockSeparation(t *testing.T) {
	c, err := clock.New(clock.DefaultTimezone, clock.DefaultReferenceTimeRFC3339)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got := c.ReferenceTime().Format(time.RFC3339); got != "2026-12-16T12:00:00-03:00" {
		t.Fatalf("unexpected reference time: %s", got)
	}

	now := c.Now()
	if now.Location().String() != "America/Santiago" {
		t.Fatalf("expected Now() location America/Santiago, got %s", now.Location())
	}
	if now.Equal(c.ReferenceTime()) {
		t.Fatal("real wall clock must remain separated from fixed business ReferenceTime")
	}

	lease := c.LeaseUntil(2 * time.Minute)
	diff := lease.Sub(now)
	if diff < 119*time.Second || diff > 121*time.Second {
		t.Fatalf("expected ~2m lease offset from Now(), got %v", diff)
	}
}
