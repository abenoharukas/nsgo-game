package scenemodel

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestMaterialFromFileToon(t *testing.T) {
	m := MaterialFromFile(&resource.Material{Shading: "toon", Toon: resource.ToonSettings{Bands: 0, Rim: .5}})
	if m.Shading != MaterialToon || m.Toon.Bands != 3 || m.Toon.Rim != .5 {
		t.Fatalf("toon = %#v", m)
	}
	m = MaterialFromFile(&resource.Material{Shading: "toon", Toon: resource.ToonSettings{Bands: 8}})
	if m.Toon.Bands != 8 {
		t.Fatalf("bands = %d", m.Toon.Bands)
	}
}
