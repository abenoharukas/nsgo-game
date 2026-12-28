package gltf_test

import (
	"encoding/json"
	"testing"

	"github.com/nsgo-dev/nsgo-game/pkg/gltf"
	"github.com/nsgo-dev/nsgo-game/pkg/math3d"
)

func TestRetroreflectionParsingAndValidation(t *testing.T) {
	docJSON := map[string]any{
		"asset":              map[string]any{"version": "2.0"},
		"extensionsUsed":     []string{"KHR_materials_retroreflection", "KHR_texture_transform"},
		"extensionsRequired": []string{"KHR_materials_retroreflection"},
		"textures":           []any{map[string]any{}},
		"materials": []any{
			map[string]any{
				"name": "Defaults",
				"extensions": map[string]any{
					"KHR_materials_retroreflection": map[string]any{},
				},
			},
			map[string]any{
				"name": "Full",
				"extensions": map[string]any{
					"KHR_materials_retroreflection": map[string]any{
						"retroreflectionFactor": 0.75,
						"retroreflectionTexture": map[string]any{
							"index":    0,
							"texCoord": 1,
							"extensions": map[string]any{
								"KHR_texture_transform": map[string]any{
									"scale": []float32{2, 2},
								},
							},
						},
					},
				},
			},
		},
	}
	raw, err := json.Marshal(docJSON)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	doc, err := gltf.Load(raw, nil)
	if err != nil {
		t.Fatalf("Load valid retroreflection failed: %v", err)
	}
	if len(doc.Materials) != 2 {
		t.Fatalf("len(Materials) = %d, want 2", len(doc.Materials))
	}

	def := doc.Materials[0]
	if def.Retroreflection == nil || def.Retroreflection.Factor != 0 || def.Retroreflection.Texture != nil {
		t.Fatalf("Defaults.Retroreflection = %+v, want zero defaults", def.Retroreflection)
	}

	full := doc.Materials[1]
	if full.Retroreflection == nil {
		t.Fatalf("Full.Retroreflection is nil")
	}
	if !math3d.ApproxEqual(full.Retroreflection.Factor, 0.75, 1e-6) {
		t.Fatalf("Full.Retroreflection.Factor = %v, want 0.75", full.Retroreflection.Factor)
	}
	if full.Retroreflection.Texture == nil || full.Retroreflection.Texture.TextureIndex != 0 || full.Retroreflection.Texture.EffectiveTexCoord() != 1 || full.Retroreflection.Texture.Transform == nil {
		t.Fatalf("Full.Retroreflection.Texture = %+v", full.Retroreflection.Texture)
	}

	// Malformed cases must fail cleanly.
	cases := []struct {
		name string
		ext  any
	}{
		{"null", nil},
		{"array", []any{}},
		{"negative_factor", map[string]any{"retroreflectionFactor": -0.1}},
		{"factor_gt_1", map[string]any{"retroreflectionFactor": 1.1}},
		{"string_factor", map[string]any{"retroreflectionFactor": "0.5"}},
		{"bad_texture_oob", map[string]any{"retroreflectionTexture": map[string]any{"index": 9}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := map[string]any{
				"asset":    map[string]any{"version": "2.0"},
				"textures": []any{map[string]any{}},
				"materials": []any{
					map[string]any{
						"extensions": map[string]any{
							"KHR_materials_retroreflection": tc.ext,
						},
					},
				},
			}
			b, err := json.Marshal(bad)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if _, err := gltf.Load(b, nil); err == nil {
				t.Fatalf("case %s: expected Load error, got nil", tc.name)
			}
		})
	}
}
