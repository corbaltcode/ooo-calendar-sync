package core

import "time"

type SyncWindows struct {
	PeriodStart   time.Time
	PeriodEnd     time.Time
	ActivityStart time.Time
	ActivityEnd   time.Time
}

func DefaultSyncWindows(now time.Time) SyncWindows {
	now = now.UTC()

	return SyncWindows{
		// Include recently started time off and requests booked up to a year ahead.
		PeriodStart: now.AddDate(0, 0, -30),
		PeriodEnd:   now.AddDate(1, 0, 0),
		// Overlap the five-minute schedule so the next run can pick up changes
		// the previous run missed or didn't finish processing.
		ActivityStart: now.Add(-10 * time.Minute),
		ActivityEnd:   now,
	}
}
