package anim3d_test

import (
	"github.com/nsgo-dev/game/pkg/anim3d"
	"github.com/nsgo-dev/game/pkg/math3d"
	"testing"
)

func TestSpringBonesResetAndApply(t *testing.T) {
	s := anim3d.NewSpringBones(anim3d.SpringChain{Root: "Hair1", Tip: "Hair2", Stiffness: .8, Drag: .4, Radius: .02})
	s.AddCollider(anim3d.SpringCollider{Bone: "Head", Radius: .1})
	p := anim3d.NewPose(2)
	if got := s.Apply(p, math3d.Mat4Identity(), 1/60.); len(got.Joints) != 2 {
		t.Fatal("pose changed")
	}
	s.Reset()
}
