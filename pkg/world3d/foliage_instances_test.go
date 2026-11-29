package world3d_test

import (
	"github.com/nsgo-dev/game/pkg/world3d"
	"testing"
)

func TestExplicitFoliageInstancesUseTerrainHeight(t *testing.T) {
	hm := world3d.NewHeightmap(3, 3, 1, 1)
	layer := world3d.FoliageLayer{Instances: []world3d.FoliageInstanceDoc{{Position: [2]float32{1, 1}, Yaw: 1, Scale: 2}}}
	got := layer.ExplicitInstances(hm)
	if len(got) != 1 || got[0].Fade != 1 {
		t.Fatalf("instances=%+v", got)
	}
}
