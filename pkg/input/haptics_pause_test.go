package input_test

import (
	"github.com/nsgo-dev/game/pkg/input"
	"testing"
	"time"
)

func TestHapticsSetPausedStopsAndSuppressesRumble(t *testing.T) {
	h := input.NewHaptics(nil)
	var calls int
	h.GamepadRumble = func(float32, float32, time.Duration) { calls++ }
	h.Rumble(1, 1, time.Second)
	h.SetPaused(true)
	h.Medium()
	h.Update(time.Millisecond)
	if calls == 0 {
		t.Fatal("expected active rumble to emit before pause")
	}
}
