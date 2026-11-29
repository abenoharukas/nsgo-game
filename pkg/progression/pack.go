// Package progression is experimental: its API and documented formats may change in a minor release. See the API stability policy.
// provides deterministic level-pack unlock rules.
package progression

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/nsgo-dev/game/pkg/loaderr"
	"go.yaml.in/yaml/v3"
)

// FormatVersion is the current level-pack YAML schema version.
const FormatVersion = 1

// Pack is a versioned collection of level unlock records.
type Pack struct {
	Version int     `yaml:"version"`
	Levels  []Level `yaml:"levels"`
}

// Level describes a level's star target and unlock threshold.
type Level struct {
	ID       string `yaml:"id"`
	Stars    int    `yaml:"stars"`
	UnlockAt int    `yaml:"unlockAt,omitempty"`
}

// Parse decodes and validates one level-pack YAML document.
func Parse(data []byte) (Pack, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var p Pack
	if err := dec.Decode(&p); err != nil {
		return Pack{}, loaderr.Locate(err, "", data, "fix the level-pack YAML")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Pack{}, errors.New("progression: expected one YAML document")
	}
	if err := p.Validate(); err != nil {
		return Pack{}, err
	}
	return p, nil
}

// Validate reports whether the pack has unique IDs and valid star thresholds.
func (p Pack) Validate() error {
	if p.Version != FormatVersion {
		return fmt.Errorf("progression: unsupported version %d", p.Version)
	}
	if len(p.Levels) == 0 {
		return errors.New("progression: level pack is empty")
	}
	seen := map[string]bool{}
	for i, l := range p.Levels {
		if l.ID == "" || strings.TrimSpace(l.ID) != l.ID || seen[l.ID] {
			return fmt.Errorf("progression: level %d has duplicate or empty id", i)
		}
		seen[l.ID] = true
		if l.Stars < 1 || l.Stars > 3 {
			return fmt.Errorf("progression: level %q stars must be 1..3", l.ID)
		}
		if l.UnlockAt < 0 {
			return fmt.Errorf("progression: level %q unlockAt is negative", l.ID)
		}
	}
	return nil
}

// Encode validates p and writes its deterministic YAML representation.
func Encode(p Pack) ([]byte, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(p); err != nil {
		_ = enc.Close()
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// Unlocked reports whether a level is available after collecting stars.
func (p Pack) Unlocked(id string, stars int) bool {
	for _, l := range p.Levels {
		if l.ID == id {
			return stars >= l.UnlockAt
		}
	}
	return false
}
