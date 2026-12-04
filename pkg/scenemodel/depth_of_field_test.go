package scenemodel

import (
	"github.com/nsgo-dev/game/pkg/scene3d"
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"testing"
)

func TestCameraDepthOfField(t *testing.T) {
	c := &Camera{Doc: sceneformat.Camera3DDoc{DOF: &sceneformat.DOFDoc{MaxBlur: 4}}}
	cam := scene3d.NewPerspectiveCamera(scene3d.Vec3Zero(), 1, 1, .1, 100)
	cfg, ok := c.DepthOfField(cam, 2)
	if !ok || cfg.FocusDistance != 5 || cfg.FocusRange != 2 || cfg.MaxBlurRadius != 8 {
		t.Fatalf("cfg=%+v ok=%v", cfg, ok)
	}
	c.Doc.DOF.MaxBlur = 0
	if _, ok := c.DepthOfField(cam, 1); ok {
		t.Fatal("zero max blur enabled DOF")
	}
}
