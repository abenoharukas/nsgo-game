package project_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/nsgo-dev/game/pkg/project"
)

const presetFeaturesYAML = `version: 2
name: Demo
id: dev.nsgo.demo
appVersion: 0.1.0
window:
  width: 640
  height: 360
export:
  presets:
    - name: steam-demo
      platform: macos
      features: [demo, desktop]
      tags: [demo]
      include: [levels/act1/*]
      exclude: [levels/act2/*]
    - platform: android
      features: [mobile]
`

func TestPresetFeatureFieldsRoundTrip(t *testing.T) {
	f, err := project.Parse([]byte(presetFeaturesYAML))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	p := f.Export.Presets[0]
	if p.Name != "steam-demo" || len(p.Features) != 2 || p.Tags[0] != "demo" || p.Include[0] != "levels/act1/*" || p.Exclude[0] != "levels/act2/*" {
		t.Fatalf("preset = %+v", p)
	}
	encoded, err := project.Encode(f)
	if err != nil {
		t.Fatalf("Encode: %v", err)
	}
	if !bytes.Equal(encoded, []byte(presetFeaturesYAML)) {
		t.Fatalf("round trip changed the file:\ngot:\n%s\nwant:\n%s", encoded, presetFeaturesYAML)
	}

	c := f.Clone()
	c.Export.Presets[0].Name = "changed"
	c.Export.Presets[0].Features[0] = "changed"
	c.Export.Presets[0].Tags[0] = "changed"
	c.Export.Presets[0].Include[0] = "changed"
	c.Export.Presets[0].Exclude[0] = "changed"
	if again, err := project.Encode(f); err != nil || !bytes.Equal(again, encoded) {
		t.Fatalf("Clone shares preset fields with the original (err %v):\n%s", err, again)
	}
	if cloned, err := project.Encode(c); err != nil || !strings.Contains(string(cloned), "name: changed") || !strings.Contains(string(cloned), "exclude: [changed]") {
		t.Fatalf("Clone lost preset fields (err %v):\n%s", err, cloned)
	}
}

func TestPresetFeatureFieldsRefused(t *testing.T) {
	for _, tc := range []struct {
		name, from, to, want string
	}{
		{"name with space", "name: steam-demo", "name: steam demo", "export.presets[0].name"},
		{"duplicate name", "- platform: android", "- name: steam-demo\n      platform: android", "export.presets[1].name"},
		{"empty feature", "features: [demo, desktop]", `features: [demo, ""]`, "export.presets[0].features[1]"},
		{"duplicate feature", "features: [demo, desktop]", "features: [demo, demo]", "export.presets[0].features[1]"},
		{"bad build tag", "tags: [demo]", "tags: [demo-build]", "export.presets[0].tags[0]"},
		{"duplicate build tag", "tags: [demo]", "tags: [demo, demo]", "export.presets[0].tags[1]"},
		{"bad pattern", "include: [levels/act1/*]", "include: ['levels/[act1']", "export.presets[0].include[0]"},
		{"pattern outside the project", "exclude: [levels/act2/*]", "exclude: [../secret/*]", "export.presets[0].exclude[0]"},
		{"absolute pattern", "exclude: [levels/act2/*]", "exclude: [/levels/*]", "export.presets[0].exclude[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := strings.Replace(presetFeaturesYAML, tc.from, tc.to, 1)
			if raw == presetFeaturesYAML {
				t.Fatalf("replacement %q not found", tc.from)
			}
			_, err := project.Parse([]byte(raw))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Parse error = %v, want one naming %s", err, tc.want)
			}
		})
	}
}
