package httpapi_test

import "time"

const slotDuration = 90 * time.Minute

func bookableDay(offsetDays int) time.Time {
	ist := time.FixedZone("IST", 5*3600+30*60)
	now := time.Now().In(ist)
	launch := time.Date(2027, 1, 5, 0, 0, 0, 0, ist)
	base := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, ist).AddDate(0, 0, 2)
	if base.Before(launch) {
		base = launch
	}
	return base.AddDate(0, 0, offsetDays)
}

func bookableSlot(offsetDays, hour, minute int) (time.Time, time.Time) {
	day := bookableDay(offsetDays)
	start := time.Date(day.Year(), day.Month(), day.Day(), hour, minute, 0, 0, day.Location())
	return start, start.Add(slotDuration)
}
