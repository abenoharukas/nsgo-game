package entities_test

import (
	"github.com/nsgo-dev/game/pkg/entities"
	"testing"
)

func TestEach2OptNilWhenOptionalMissing(t *testing.T) {
	w := entities.NewWorld()
	a := w.Spawn()
	b := w.Spawn()
	entities.Set(w, a, 1)
	entities.Set(w, a, "a")
	entities.Set(w, b, 2)
	entities.Set(w, b, "b")
	entities.Set(w, b, true)
	var nils, full int
	entities.Each2Opt[int, string, bool](w, func(_ entities.Entity, _ *int, _ *string, c *bool) bool {
		if c == nil {
			nils++
		} else {
			full++
		}
		return true
	})
	if nils != 1 || full != 1 {
		t.Fatalf("nil=%d full=%d", nils, full)
	}
}
