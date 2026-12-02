package assetcheck_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nsgo-dev/game/pkg/tooling/assetcheck"
)

func TestCheckSceneParametersReportsMissingDeclarationAndAsset(t *testing.T) {
	fsys := fstest.MapFS{
		"game.yaml": {Data: []byte("version: 1\nname: Demo\n")},
		"scenes/enemy.scene.yaml": {Data: []byte(`version: 4
parameters:
  - name: speed
    type: float
    default: 3.5
    bind:
      - object: body
        component: mover
        field: speed
  - name: meshFile
    type: asset
    default: models/missing_default.glb
    bind:
      - object: body
        field: model
layers:
  - name: main
    objects:
      - id: body
        components:
          mover:
            speed: 3.5
`)},
		"scenes/level.scene.yaml": {Data: []byte(`version: 4
layers:
  - name: main
    objects:
      - id: e1
        scene: scenes/enemy.scene.yaml
        parameters:
          unknownParam: 10
`)},
	}

	report, err := assetcheck.Check(fsys)
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	var sawMissingDefault, sawUnknownParam bool
	for _, p := range report.Problems {
		if p.File == "scenes/enemy.scene.yaml" && strings.Contains(p.Message, "models/missing_default.glb") && p.Line == 12 {
			sawMissingDefault = true
		}
		if p.File == "scenes/level.scene.yaml" && strings.Contains(p.Message, `unknown parameter "unknownParam"`) && p.Line == 8 && p.Object == "e1" {
			sawUnknownParam = true
		}
	}
	if !sawMissingDefault {
		t.Errorf("expected missing asset default problem on scenes/enemy.scene.yaml:12, got %+v", report.Problems)
	}
	if !sawUnknownParam {
		t.Errorf("expected unknown parameter problem on scenes/level.scene.yaml:8 (object e1), got %+v", report.Problems)
	}
}
