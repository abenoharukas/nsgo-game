package resource_test

import (
	"github.com/nsgo-dev/game/pkg/resource"
	"testing"
)

func TestMusicRoundTrip(t *testing.T) {
	m, err := resource.ParseAs[*resource.Music]([]byte("type: music\nversion: 1\nbpm: 120\nbeatsPerBar: 4\nclips:\n  - {name: explore, source: music/explore.wav, loop: true}\n  - {name: combat, stems: [music/drums.wav, music/lead.wav]}\nplaylist: {order: shuffle, crossfade: 2, seed: 9}\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Clips) != 2 || m.Playlist.Seed != 9 {
		t.Fatal("music not decoded")
	}
	if _, err := resource.Encode(m); err != nil {
		t.Fatal(err)
	}
}
