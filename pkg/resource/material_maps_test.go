package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestMaterialMapsRoundTripAndValidation(t *testing.T) {
	data := []byte(`type: material
version: 1
baseColor: '#ffffff'
normalMap:
  texture: textures/wall_normal.png
  scale: 0.7
ormMap: textures/wall_orm.png
emissiveMap:
  texture: textures/runes.png
  strength: 2
alpha:
  mode: cutout
  cutoff: 0.5
cull: back
depth:
  write: auto
  test: true
uv:
  scale: [4, 4]
  offset: [0, 0]
  triplanar: true
filter: linearMipmap
repeat: true
vertexColors: true
shading: pbr
toon:
  bands: 3
  rim: 0.4
`)
	r, err := resource.ParseAs[*resource.Material](data)
	if err != nil {
		t.Fatal(err)
	}
	if r.NormalMap == nil || r.NormalMap.Texture != "textures/wall_normal.png" || r.Alpha.Mode != "cutout" || !r.UV.Triplanar {
		t.Fatalf("fields not decoded: %#v", r)
	}
	encoded, err := resource.Encode(r)
	if err != nil {
		t.Fatal(err)
	}
	r2, err := resource.ParseAs[*resource.Material](encoded)
	if err != nil {
		t.Fatal(err)
	}
	if string(encoded) == "" || r2.EmissiveMap == nil || r2.Toon.Bands != 3 {
		t.Fatalf("round trip lost fields: %s", encoded)
	}
}

func TestMaterialMapsRejectUnknownAndBadPaths(t *testing.T) {
	if _, err := resource.Parse([]byte("type: material\nversion: 1\nnormalMap:\n  texture: ../bad.png\n")); err == nil {
		t.Fatal("expected invalid texture path")
	}
	if _, err := resource.Parse([]byte("type: material\nversion: 1\nshading: wire\n")); err == nil {
		t.Fatal("expected invalid shading")
	}
	if _, err := resource.Parse([]byte("type: material\nversion: 1\nunknown: true\n")); err == nil {
		t.Fatal("expected unknown field")
	}
}
