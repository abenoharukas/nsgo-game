package sceneformat_test

import (
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"testing"
)

func TestCloth3DComponentSchema(t *testing.T) {
	reg := sceneformat.PhysicsComponentRegistry()
	got, err := reg.Resolve(sceneformat.Cloth3DComponentName, map[string]any{"cols": 4.0, "rows": 3.0, "pinTopLeft": true})
	if err != nil {
		t.Fatal(err)
	}
	if got.Values["cols"] != float64(4) || got.Values["rows"] != float64(3) {
		t.Fatalf("values=%v", got.Values)
	}
	if _, err := reg.Resolve(sceneformat.Cloth3DComponentName, map[string]any{"bogus": true}); err == nil {
		t.Fatal("unknown field accepted")
	}
}
