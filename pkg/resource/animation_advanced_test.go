package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestAnimationAdvancedTracks(t *testing.T) {
	a, err := resource.ParseAs[*resource.Animation]([]byte("type: animation\nversion: 1\nlength: 1\nevents:\n  - {time: 0.2, name: hit, args: {dir: left, count: 2}}\nsounds:\n  - {time: 0.3, sound: sounds/hit.sound.yaml}\nclips:\n  - {time: 0.4, target: weapon, clip: anims/glow.animation.yaml}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if a.Events[0].Args["dir"] != "left" || len(a.Sounds) != 1 || len(a.Clips) != 1 {
		t.Fatal("advanced tracks missing")
	}
}
