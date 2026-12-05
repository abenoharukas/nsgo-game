package cutscene_test

import (
	"testing"
	"time"

	"github.com/nsgo-dev/game/pkg/cutscene"
	"github.com/nsgo-dev/game/pkg/scene3d"
	"github.com/nsgo-dev/game/pkg/sceneformat"
	"github.com/nsgo-dev/game/pkg/scenemodel"
)

func TestSpringTrackSeekIsDeterministic(t *testing.T) {
	doc := &sceneformat.SceneDoc{Version: sceneformat.CurrentVersion, Layers: []sceneformat.LayerDoc{{Name: "world", Objects: []sceneformat.ObjectDoc{{ID: "root", Children: []sceneformat.ObjectDoc{{ID: "other"}, {ID: "mid", Children: []sceneformat.ObjectDoc{{ID: "tip", Y: -1}}}}}}}}}
	built, err := scenemodel.Build(doc, scene3d.NewNode("root"), nil)
	if err != nil {
		t.Fatal(err)
	}
	const text = `version: 2
kind: timeline
length: 2s
tracks:
  - kind: spring
    root: root
    tip: tip
    spring: {stiffness: 1, drag: 0.4, gravity: [0, -1, 0]}
    clips:
      - {start: 0s, duration: 2s}
`
	c, err := cutscene.Parse([]byte(text))
	if err != nil {
		t.Fatal(err)
	}
	p, err := cutscene.NewTimelinePlayer(c, cutscene.TimelineTarget{Scene3D: &cutscene.Scene3DTarget{Built: built}})
	if err != nil {
		t.Fatal(err)
	}
	p.Seek(time.Second)
	want := built.Objects["mid"].Local.Rot
	p.Seek(2 * time.Second)
	p.Seek(time.Second)
	got := built.Objects["mid"].Local.Rot
	if got != want {
		t.Fatalf("Seek(1s) changed after seeking through 2s: got %+v want %+v", got, want)
	}
}
