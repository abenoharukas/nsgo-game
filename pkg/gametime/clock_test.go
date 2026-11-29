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
