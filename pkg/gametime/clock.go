// Package gametime provides deterministic in-game calendar clocks.
package gametime

import "time"

type Date struct {
	Day          int
	Hour, Minute int
}
type Clock struct {
	DayLength     time.Duration
	DaysPerSeason int
	Season        int
	Day           int
	Minute        int
}

func (c Clock) Now() Date { return Date{Day: c.Day, Hour: c.Minute / 60, Minute: c.Minute % 60} }
func (c *Clock) Step(dt time.Duration) {
	if c == nil || c.DayLength <= 0 || dt <= 0 {
		return
	}
	c.Minute += int((dt.Minutes() * 1440) / c.DayLength.Minutes())
	c.normalize()
}
func (c *Clock) SkipTo(hour int) {
	if c == nil {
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
