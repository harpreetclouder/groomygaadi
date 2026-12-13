package testharness

import "time"

// SlotDuration is the launch arrival window.
const SlotDuration = 90 * time.Minute

var istZone = time.FixedZone("IST", 5*3600+30*60)

// BookableDay returns an IST date on or after 5 January 2027, at least two days ahead.
func BookableDay(offsetDays int) time.Time {
	now := time.Now().In(istZone)
	launch := time.Date(2027, 1, 5, 0, 0, 0, 0, istZone)
	base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, istZone).AddDate(0, 0, 2)
	if base.Before(launch) {
		base = launch
	}
	return base.AddDate(0, 0, offsetDays)
}

// BookableStart returns a 90-minute launch window start on the given IST day.
func BookableStart(day time.Time, hour, minute int) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, istZone)
}
