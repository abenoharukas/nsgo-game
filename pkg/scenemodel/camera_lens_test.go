package scenemodel_test

import (
	"math"
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/game/pkg/scene3d"
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"github.com/nsgo-dev/game/pkg/scenemodel"
)

func TestActiveCameraResolvesFocalLengthAndShift(t *testing.T) {
	doc := &sceneformat.SceneDoc{
		Version: sceneformat.CurrentVersion,
		Layers: []sceneformat.LayerDoc{{
			Name: "world",
			Objects: []sceneformat.ObjectDoc{{ID: "cam", PosZ: 8, Camera: &sceneformat.Camera3DDoc{
				Current:     true,
				FocalLength: sceneformat.Float32(50),
				ShiftY:      sceneformat.Float32(0.2),
			}}},
		}},
	}
	built, err := scenemodel.Build(doc, scene3d.NewScene().Root(), scenemodel.NewAssets(fstest.MapFS{}))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		aspect  float32
		wantDeg float64
	}{{16.0 / 9, 22.895}, {9.0 / 16, 39.598}} {
		cam, ok := built.ActiveCamera(tc.aspect)
		if !ok {
			t.Fatal("no active camera")
		}
		if got := float64(cam.Projection.FOVY) * 180 / math.Pi; math.Abs(got-tc.wantDeg) > 0.01 {
			t.Fatalf("aspect %v: FOVY = %v degrees, want about %v", tc.aspect, got, tc.wantDeg)
		}
		if cam.Projection.ShiftX != 0 || cam.Projection.ShiftY != 0.2 {
			t.Fatalf("aspect %v: shift = (%v, %v), want (0, 0.2)", tc.aspect, cam.Projection.ShiftX, cam.Projection.ShiftY)
		}
	}
}
