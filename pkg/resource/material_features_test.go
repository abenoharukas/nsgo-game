package resource

import "testing"

func TestMaterialFeaturesValidate(t *testing.T) {
	s := float32(-1)
	m := Material{Header: Header{Type: "material", Version: 1}, Rim: RimSettings{Amount: .5, Tint: .2}, Backlight: BacklightSettings{Color: "#ff9966", Strength: &s}}
	if err := m.Validate(); err == nil {
		t.Fatal("expected invalid backlight strength")
	}
	s = 1
	m.Backlight.Strength = &s
	if err := m.Validate(); err != nil {
		t.Fatal(err)
	}
	m.Anisotropy.Strength = 1.1
	if err := m.Validate(); err == nil {
		t.Fatal("expected invalid anisotropy")
	}
}
