package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestSoundRoundTrip(t *testing.T) {
	s, err := resource.ParseAs[*resource.Sound]([]byte("type: sound\nversion: 1\nbus: effects\nlimit: 4\nmode: randomNoRepeat\npitch: [0.92, 1.08]\nvolume: [0.8, 1]\nvariants:\n  - {source: sfx/a.wav, weight: 2}\n  - {source: sfx/b.wav}\nspatial: {near: 1, far: 25, rolloff: inverse}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Variants) != 2 || s.Mode != "randomNoRepeat" {
		t.Fatal("sound not decoded")
	}
	if _, err := resource.Encode(s); err != nil {
		t.Fatal(err)
	}
}
