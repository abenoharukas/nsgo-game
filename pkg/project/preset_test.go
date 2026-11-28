package project_test

import (
	"github.com/nsgo-dev/game/pkg/project"
	"testing"
)

func TestPresetFeatureFields(t *testing.T) {
	p := project.Preset{Name: "demo", Platform: "macos", Features: []string{"demo", "desktop"}, Tags: []string{"demo"}, Exclude: []string{"levels/act2/**"}}
	if p.Name != "demo" || len(p.Features) != 2 || p.Exclude[0] == "" {
		t.Fatal(p)
	}
}
