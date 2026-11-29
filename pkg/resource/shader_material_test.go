package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestShaderMaterialRoundTrip(t *testing.T) {
	data := []byte(`type: material
version: 1
shader: shaders/water.wgsl
params:
  float:
    timeScale: 2
  vec4:
    tint: [1, 0.5, 0.2, 1]
  color:
    foam: '#ffffff'
  texture:
    noise: textures/noise.png
`)
	m, err := resource.ParseAs[*resource.Material](data)
	if err != nil {
		t.Fatal(err)
	}
	if m.Shader != "shaders/water.wgsl" || m.Params.Scalars["timeScale"] != 2 {
		t.Fatalf("decoded %#v", m)
	}
	out, err := resource.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := resource.Parse(out); err != nil {
		t.Fatal(err)
	}
}
func TestShaderMaterialValidation(t *testing.T) {
	bad := []byte("type: material\nversion: 1\nshader: shaders/water.txt\n")
	if _, err := resource.Parse(bad); err == nil {
		t.Fatal("expected shader extension error")
	}
	bad = []byte("type: material\nversion: 1\nshader: shaders/water.wgsl\ntexture: textures/a.png\n")
	if _, err := resource.Parse(bad); err == nil {
		t.Fatal("expected mixed material fields error")
	}
	bad = []byte("type: material\nversion: 1\nshader: shaders/water.wgsl\nparams:\n  texture:\n    noise: ../noise.png\n")
	if _, err := resource.Parse(bad); err == nil {
		t.Fatal("expected invalid parameter texture")
	}
}
