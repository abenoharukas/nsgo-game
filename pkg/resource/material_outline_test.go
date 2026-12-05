package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"strings"
	"testing"
)

func TestMaterialOutlineValidate(t *testing.T) {
	tests := []struct{ name, yaml, path string }{
		{"bad color", "color: nope\nwidth: 1", "outline.color"},
		{"bad width", "color: '#000'\nwidth: 0", "outline.width"},
		{"bad space", "color: '#000'\nwidth: 1\nspace: foo", "outline.space"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := resource.Material{Header: resource.NewHeader(resource.KindMaterial), Outline: &resource.OutlineSettings{Color: "#000", Width: 1}}
			if strings.Contains(tt.yaml, "nope") {
				m.Outline.Color = "nope"
			}
			if strings.Contains(tt.yaml, "width: 0") {
				m.Outline.Width = 0
			}
			if strings.Contains(tt.yaml, "space: foo") {
				m.Outline.Space = "foo"
			}
			err := m.Validate()
			if err == nil || !strings.Contains(err.Error(), tt.path) {
				t.Fatalf("err=%v", err)
			}
		})
	}
}
