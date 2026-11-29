package sceneformat_test

import (
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"testing"
)

func TestBehaviorComponentSchemas(t *testing.T) {
	reg := sceneformat.NewComponentRegistry()
	if err := func() error {
		for _, n := range []string{"platform", "eight_direction", "tile_movement", "car", "drag_drop", "turret", "line_of_sight", "path_agent"} {
			t, _ := sceneformat.InputBehaviorComponent(n)
			if err := reg.Register(t); err != nil {
				return err
			}
		}
		return nil
	}(); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"platform", "eight_direction", "tile_movement", "car", "drag_drop", "turret", "line_of_sight", "path_agent"} {
		if _, ok := reg.Lookup(n); !ok {
			t.Fatalf("missing %s", n)
		}
	}
	_, ok := sceneformat.InputBehaviorComponent("unknown")
	if ok {
		t.Fatal("unknown behavior accepted")
	}
}
