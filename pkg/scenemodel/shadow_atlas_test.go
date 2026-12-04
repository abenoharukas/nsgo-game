package scenemodel_test

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/game/pkg/render3d"
	"github.com/nsgo-dev/game/pkg/scene3d"
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"github.com/nsgo-dev/game/pkg/scenemodel"
)

func TestShadowedSpotLightsReturnsVisibleDocumentOrderAndCap(t *testing.T) {
	objects := make([]sceneformat.ObjectDoc, 0, render3d.MaxShadowedSpotLights+2)
	for i := range render3d.MaxShadowedSpotLights + 2 {
		objects = append(objects, sceneformat.ObjectDoc{ID: "spot" + fmt.Sprint(i), Light: &sceneformat.LightDoc{Kind: sceneformat.LightSpot, Shadows: true, Range: float32(i + 1)}})
	}
	objects[1].Visible = sceneformat.Bool(false)
	doc := &sceneformat.SceneDoc{Version: sceneformat.CurrentVersion, Layers: []sceneformat.LayerDoc{{Name: "main", Objects: objects}}}
	built, err := scenemodel.Build(doc, scene3d.NewScene().Root(), nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	built.Lights[2].Node.SetEnabled(false)
	got := built.ShadowedSpotLights()
	if built.ShadowedSpotLightCount() != render3d.MaxShadowedSpotLights {
		t.Fatalf("ShadowedSpotLightCount = %d, want %d", built.ShadowedSpotLightCount(), render3d.MaxShadowedSpotLights)
	}
	if len(got) != render3d.MaxShadowedSpotLights {
		t.Fatalf("len(ShadowedSpotLights) = %d, want %d", len(got), render3d.MaxShadowedSpotLights)
	}
	wantRanges := []float32{1, 4, 5, 6}
	for i, want := range wantRanges {
		if got[i].Range != want {
			t.Errorf("spot[%d].Range = %v, want %v", i, got[i].Range, want)
		}
	}
}

func TestShadowedSpotLightsNilBuilt(t *testing.T) {
	var built *scenemodel.Built
	if got := built.ShadowedSpotLights(); got != nil {
		t.Fatalf("nil Built ShadowedSpotLights = %#v, want nil", got)
	}
}
