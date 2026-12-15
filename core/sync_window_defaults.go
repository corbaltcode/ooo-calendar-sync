package core

import "time"

type SyncWindows struct {
	PeriodStart   time.Time
	PeriodEnd     time.Time
	ActivityStart time.Time
	ActivityEnd   time.Time
}

// DefaultSyncWindows returns the default time-off and activity windows in UTC.
// The time-off window spans from 30 days before now to one year after now,
// covering recently started time off and time off scheduled in advance.
// The activity window spans the 10 minutes leading up to now. With Lambda
// runs scheduled every five minutes, the overlap gives the next run another
// chance to process changes the previous run missed or couldn't finish.
func DefaultSyncWindows(now time.Time) SyncWindows {
	now = now.UTC()

	return SyncWindows{
		PeriodStart:   now.AddDate(0, 0, -30),
		PeriodEnd:     now.AddDate(1, 0, 0),
		ActivityStart: now.Add(-10 * time.Minute),
		ActivityEnd:   now,
	}
}
