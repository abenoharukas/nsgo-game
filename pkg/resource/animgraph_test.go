package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestAnimGraphRoundTrip(t *testing.T) {
	g, err := resource.ParseAs[*resource.AnimGraph]([]byte("type: animgraph\nversion: 1\nmodel: models/hero.glb\nparams: [{name: speed, type: float}]\nroot:\n  layers:\n    - name: base\n      machine:\n        entry: locomotion\n        states:\n          - {name: locomotion, blend1d: {param: speed, samples: [{at: 0, clip: Idle}, {at: 2, clip: Walk}]}}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if g.Root.Layers[0].Machine.States[0].Blend1D == nil {
		t.Fatal("graph not decoded")
	}
	if _, err := resource.Encode(g); err != nil {
		t.Fatal(err)
	}
}
