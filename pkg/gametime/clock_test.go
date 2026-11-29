package gametime_test

import (
	"github.com/nsgo-dev/game/pkg/gametime"
	"testing"
	"time"
)

func TestClockStepAndSkip(t *testing.T) {
	c := gametime.Clock{DayLength: 24 * time.Second, DaysPerSeason: 2, Day: 1}
	c.Step(time.Second)
	if n := c.Now(); n.Hour != 1 {
		t.Fatal(n)
	}
	c.SkipTo(23)
	c.Step(2 * time.Second)
	if c.Season != 0 || c.Day != 2 {
		t.Fatalf("clock=%+v", c)
	}
}

func TestClockRejectsInvalidSleepHour(t *testing.T) {
	c := gametime.Clock{DayLength: 24 * time.Second, Day: 1, Minute: 120}
	c.SkipTo(-1)
	c.SkipTo(24)
	if got := c.Now(); got.Day != 1 || got.Hour != 2 || got.Minute != 0 {
		t.Fatalf("clock changed for invalid sleep hour: %+v", got)
	}
}
