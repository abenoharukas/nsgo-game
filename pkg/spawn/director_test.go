package spawn_test

import (
	"github.com/nsgo-dev/game/pkg/spawn"
	"testing"
	"time"
)

func TestDirectorDeterministicTimeline(t *testing.T) {
	d := spawn.Director{Waves: []spawn.Wave{{At: time.Second, Groups: []spawn.Group{{Kind: "bat", Count: 2, Interval: time.Second}}}}}
	if got := d.Step(time.Second); len(got) != 1 || got[0].Kind != "bat" {
		t.Fatalf("first=%v", got)
	}
	if got := d.Step(time.Second); len(got) != 1 || got[0].Index != 1 {
		t.Fatalf("second=%v", got)
	}
	if got := d.Step(time.Second); len(got) != 0 {
		t.Fatalf("extra=%v", got)
	}
}
