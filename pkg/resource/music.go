package resource

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/loaderr"
	"io/fs"
)

// Music is a deterministic adaptive music piece with clips and bar-synced transitions.
type Music struct {
	Header      `yaml:",inline"`
	Name        string            `yaml:"name,omitempty"`
	BPM         float32           `yaml:"bpm"`
	BeatsPerBar int               `yaml:"beatsPerBar"`
	Clips       []MusicClip       `yaml:"clips"`
	Transitions []MusicTransition `yaml:"transitions,omitempty"`
	Playlist    *MusicPlaylist    `yaml:"playlist,omitempty"`
}
type MusicClip struct {
	Name   string   `yaml:"name"`
	Source string   `yaml:"source,omitempty"`
	Stems  []string `yaml:"stems,omitempty"`
	Loop   bool     `yaml:"loop,omitempty"`
	Next   string   `yaml:"next,omitempty"`
}
type MusicTransition struct {
	From    string  `yaml:"from"`
	To      string  `yaml:"to"`
	At      string  `yaml:"at"`
	FadeOut float32 `yaml:"fadeOut,omitempty"`
	FadeIn  float32 `yaml:"fadeIn,omitempty"`
	Via     string  `yaml:"via,omitempty"`
}
type MusicPlaylist struct {
	Order     string  `yaml:"order"`
	Crossfade float32 `yaml:"crossfade,omitempty"`
	Seed      uint64  `yaml:"seed,omitempty"`
}

func (m *Music) Kind() Kind { return KindMusic }
func (m *Music) Validate() error {
	if m == nil {
		return loaderr.Errorf("", "provide music", "resource: nil music")
	}
	if err := m.Header.validate(KindMusic); err != nil {
		return err
	}
	if m.BPM <= 0 || m.BeatsPerBar <= 0 {
		return fmt.Errorf("resource: music bpm and beatsPerBar must be positive")
	}
	seen := map[string]bool{}
	for i, c := range m.Clips {
		if c.Name == "" || seen[c.Name] {
			return fmt.Errorf("resource: music clip %d has duplicate or empty name", i)
		}
		seen[c.Name] = true
		if c.Source != "" && (!fs.ValidPath(c.Source) || c.Source == ".") {
			return fmt.Errorf("resource: music source %q is invalid", c.Source)
		}
		for _, p := range c.Stems {
			if !fs.ValidPath(p) || p == "." {
				return fmt.Errorf("resource: music stem %q is invalid", p)
			}
		}
	}
	if m.Playlist != nil && m.Playlist.Order != "" && m.Playlist.Order != "linear" && m.Playlist.Order != "shuffle" {
		return fmt.Errorf("resource: music playlist order %q is invalid", m.Playlist.Order)
	}
	return nil
}
