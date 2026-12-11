package core

import (
	"testing"
	"time"
)

func TestDefaultSyncWindows(t *testing.T) {
	// This is 00:02 UTC, so the activity window crosses midnight.
	now := time.Date(2026, time.December, 7, 19, 2, 0, 0,
		time.FixedZone("UTC-5", -5*60*60))

	want := SyncWindows{
		PeriodStart:   time.Date(2026, time.November, 8, 0, 2, 0, 0, time.UTC),
		PeriodEnd:     time.Date(2027, time.December, 8, 0, 2, 0, 0, time.UTC),
		ActivityStart: time.Date(2026, time.December, 7, 23, 52, 0, 0, time.UTC),
		ActivityEnd:   time.Date(2026, time.December, 8, 0, 2, 0, 0, time.UTC),
	}

	windows := DefaultSyncWindows(now)
	if windows != want {
		t.Errorf("DefaultSyncWindows(%v) = %+v\nwant %+v", now, windows, want)
	}
}
