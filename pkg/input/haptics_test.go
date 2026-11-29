package input_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/input"
)

func TestHapticsPresetsAndPause(t *testing.T) {
	var events []struct{ low, high float32 }
	h := input.NewHaptics(nil)
	h.GamepadRumble = func(low, high float32, _ time.Duration) {
		events = append(events, struct{ low, high float32 }{low, high})
	}
	h.PlayPreset(input.PresetHeavyHit)
	if !h.Rumbling() || len(events) != 1 || events[0].low != 0.9 {
		t.Fatalf("heavy hit = rumbling %v events %+v", h.Rumbling(), events)
	}
	h.SetPaused(true)
	if !h.Paused() || h.Rumbling() || len(events) != 2 || events[1].low != 0 {
		t.Fatalf("pause = paused %v rumbling %v events %+v", h.Paused(), h.Rumbling(), events)
	}
	h.PlayPreset(input.PresetHit)
	if h.Rumbling() {
		t.Fatal("paused haptics started a preset")
	}
	h.SetPaused(false)
	h.PlayPreset(input.PresetExplosion)
	if !h.Rumbling() {
		t.Fatal("unpaused haptics did not start explosion")
	}
}

func TestHapticsPresetRespectsVibrationScale(t *testing.T) {
	var low, high float32
	h := input.NewHaptics(nil)
	h.GamepadRumble = func(l, hi float32, _ time.Duration) { low, high = l, hi }
	h.SetVibrationScale(0.5)
	h.PlayPreset(input.PresetHit)
	if low != 0.225 || high != 0.15 {
		t.Fatalf("scaled hit = (%v, %v), want (0.225, 0.15)", low, high)
	}
}
