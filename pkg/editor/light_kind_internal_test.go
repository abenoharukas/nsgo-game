package editor

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/sceneformat"
)

func TestSetLightKindFromAreaKeepsSceneValid(t *testing.T) {
	for _, kind := range []sceneformat.LightKind{sceneformat.LightDirectional, sceneformat.LightPoint, sceneformat.LightSpot} {
		t.Run(string(kind), func(t *testing.T) {
			l := &sceneformat.LightDoc{Kind: sceneformat.LightArea, Size: &[2]float32{2, 1}, Range: 6}
			setLightKind(l, kind)
			if l.Size != nil {
				t.Fatalf("Size = %v after switching to %s, want nil", *l.Size, kind)
			}
			doc := &sceneformat.SceneDoc{
				Version: sceneformat.CurrentVersion,
				Layers:  []sceneformat.LayerDoc{{Name: "world", Objects: []sceneformat.ObjectDoc{{ID: "lamp", Light: l}}}},
			}
			if err := sceneformat.Validate(doc); err != nil {
				t.Fatalf("Validate after switching to %s: %v", kind, err)
			}
		})
	}
}
