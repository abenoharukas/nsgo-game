//go:build !release

package particles_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/sprite"
	"github.com/nsgo-dev/nsgo/core"
)

func TestEmitterStatsCountsParticleDraws(t *testing.T) {
	e := newConfiguredEmitter(11)
	e.Stats = &sprite.DrawCounter{}
	e.Update(100 * time.Millisecond)
	count := e.Count()
	if count == 0 {
		t.Fatal("emitter spawned no particles")
	}
	var d core.Drawing
	e.Draw(&d)
	if e.Stats.SingleCalls != count || e.Stats.AtlasCalls != 0 {
		t.Fatalf("emitter stats = %+v, want %d tinted singles", e.Stats, count)
	}
	if e.Stats.Reasons["tint"] != count {
		t.Fatalf("emitter reasons = %v, want tint %d", e.Stats.Reasons, count)
	}
}
