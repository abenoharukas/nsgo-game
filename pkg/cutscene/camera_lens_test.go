package cutscene_test

import (
	"math"
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/cutscene"
	"github.com/nsgo-dev/game/pkg/sceneformat"
)

func TestTimeline3DCameraFromDocResolvesFocalLength(t *testing.T) {
	doc := &sceneformat.SceneDoc{
		Version: sceneformat.CurrentVersion,
		Layers: []sceneformat.LayerDoc{{
			Name: "world",
			Objects: []sceneformat.ObjectDoc{
				{ID: "lens", PosZ: 8, Camera: &sceneformat.Camera3DDoc{Current: true, FocalLength: sceneformat.Float32(50), ShiftX: sceneformat.Float32(-0.1)}},
				{ID: "other", PosZ: 4, Camera: &sceneformat.Camera3DDoc{FOV: sceneformat.Float32(30)}},
			},
		}},
	}
	c := cutscene.Cutscene{
		Version: cutscene.CurrentVersion,
		Kind:    cutscene.KindTimeline,
		Length:  cutscene.Duration(3 * time.Second),
		Tracks: []cutscene.Track{{
			Kind: cutscene.TrackCamera,
			Clips: []cutscene.Clip{
				{ID: "other", Start: cutscene.Duration(time.Second), Duration: cutscene.Duration(time.Second), Action: cutscene.ActionUseCamera, Target: "other"},
				{ID: "lens", Start: cutscene.Duration(2 * time.Second), Duration: cutscene.Duration(time.Second), Action: cutscene.ActionUseCamera, Target: "lens"},
			},
		}},
	}
	for _, tc := range []struct {
		aspect  float32
		wantDeg float64
	}{{16.0 / 9, 22.895}, {9.0 / 16, 39.598}} {
		tl, err := cutscene.NewTimelinePlayer(c, cutscene.TimelineTarget{Scene3D: &cutscene.Scene3DTarget{Doc: doc, Aspect: tc.aspect}})
		if err != nil {
			t.Fatal(err)
		}
		for _, at := range []time.Duration{0, 2500 * time.Millisecond} {
			tl.Seek(at)
			cam, ok := tl.Camera3D()
			if !ok {
				t.Fatalf("aspect %v at %v: no camera", tc.aspect, at)
			}
			if got := float64(cam.Projection.FOVY) * 180 / math.Pi; math.Abs(got-tc.wantDeg) > 0.01 {
				t.Fatalf("aspect %v at %v: FOVY = %v degrees, want about %v", tc.aspect, at, got, tc.wantDeg)
			}
			if cam.Projection.ShiftX != -0.1 {
				t.Fatalf("aspect %v at %v: ShiftX = %v, want -0.1", tc.aspect, at, cam.Projection.ShiftX)
			}
		}
	}
}
