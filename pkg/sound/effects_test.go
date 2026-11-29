package sound_test

import (
	"github.com/nsgo-dev/game/pkg/sound"
	"testing"
)

func TestDynamicsEffects(t *testing.T) {
	samples := []float64{2, -2, .2}
	limiter := sound.Limiter(-6)
	limiter.ProcessSamples(samples, 48000, 1)
	if samples[0] > .51 || samples[1] < -.51 {
		t.Fatal(samples)
	}
	compressor := sound.Compressor(-6, 4, 1, 1)
	compressor.ProcessSamples(samples, 48000, 1)
	equalizer := sound.EQ(6)
	equalizer.ProcessSamples(samples, 48000, 1)
}
