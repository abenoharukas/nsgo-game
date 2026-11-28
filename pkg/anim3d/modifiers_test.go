package anim3d_test

import (
	"github.com/nsgo-dev/game/pkg/anim3d"
	"testing"
)

func TestModifierStackInfluence(t *testing.T) {
	p := anim3d.NewPose(1)
	s := anim3d.NewModifierStack(anim3d.PoseModifierFunc(func(p *anim3d.Pose, _ float32) { p.Joints[0].Position.X = 4 }))
	s.SetInfluence(0, 0)
	if s.Apply(p, 0).Joints[0].Position.X != 0 {
		t.Fatal("zero influence applied")
	}
	s.SetInfluence(0, 1)
	if s.Apply(p, 0).Joints[0].Position.X != 4 {
		t.Fatal("modifier missing")
	}
}
