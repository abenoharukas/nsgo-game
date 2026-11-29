// Package gametime is experimental: its API and documented formats may change in a minor release. See the API stability policy.
// provides deterministic in-game calendar clocks.
package gametime

import "time"

// Date is the current in-game calendar date and time.
type Date struct {
	// Day is the one-based day within the current season.
	Day int
	// Hour is the in-game hour.
	Hour int
	// Minute is the in-game minute within the hour.
	Minute int
}

// Clock advances a deterministic in-game calendar without reading the device clock.
type Clock struct {
	// DayLength is the real duration of one in-game day.
	DayLength time.Duration
	// DaysPerSeason is the number of days before Season advances. Zero disables rollover.
	DaysPerSeason int
	// Season is the zero-based current season.
	Season int
	// Day is the one-based current day within the season.
	Day int
	// Minute is the current minute within the day, in [0, 1440).
	Minute int
}

// Now returns the current in-game date and time.
func (c Clock) Now() Date { return Date{Day: c.Day, Hour: c.Minute / 60, Minute: c.Minute % 60} }

// Step advances the clock by dt. Non-positive durations and clocks without a positive DayLength are ignored.
func (c *Clock) Step(dt time.Duration) {
	if c == nil || c.DayLength <= 0 || dt <= 0 {
		return
	}
	c.Minute += int((dt.Minutes() * 1440) / c.DayLength.Minutes())
	c.normalize()
}

// SkipTo advances to the next occurrence of hour, or to that hour today when it has not passed yet.
func (c *Clock) SkipTo(hour int) {
	if c == nil || hour < 0 || hour >= 24 {
		return
	}
	if hour*60 <= c.Minute {
		c.Day++
	}
	c.Minute = hour * 60
	c.normalize()
}
func (c *Clock) normalize() {
	for c.Minute >= 1440 {
		c.Minute -= 1440
		c.Day++
	}
	if c.DayLength <= 0 {
		c.DayLength = 24 * time.Hour
	}
	if c.DaysPerSeason > 0 {
		for c.Day > c.DaysPerSeason {
			c.Day -= c.DaysPerSeason
			c.Season++
		}
	}
}
