package scenemodel

import (
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"testing"
)

func TestEnvironmentGlowResolvesBloom(t *testing.T) {
	e, err := buildEnvironment(&sceneformat.EnvironmentDoc{Glow: &sceneformat.GlowDoc{Intensity: 1.2, Threshold: 2, SoftKnee: .3, Radius: 4, HalfRes: false}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !e.HasBloom || e.Bloom.Intensity != 1.2 || e.Bloom.Radius != 4 || e.Bloom.HalfRes {
		t.Fatalf("%+v", e.Bloom)
	}
}
