package match3

import (
	"bytes"
	"fmt"
	"github.com/nsgo-dev/game/pkg/loaderr"
	"go.yaml.in/yaml/v3"
	"io"
)

// Level is a validated version-one match-3 level definition.
type Level struct {
	// Version is the level format version and must be 1.
	Version int `yaml:"version"`
	// Width is the number of columns and must be at least 3.
	Width int `yaml:"width"`
	// Height is the number of rows and must be at least 3.
	Height int `yaml:"height"`
	// Moves is the maximum number of moves and must be positive.
	Moves int `yaml:"moves"`
	// Goal is the target score or progress count and must be positive.
	Goal int `yaml:"goal"`
	// Cells contains one tile value for every cell in row-major order.
	Cells []int `yaml:"cells"`
}

// ParseLevel decodes and validates a version-one level YAML document.
func ParseLevel(data []byte) (Level, error) {
	var l Level
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&l); err != nil {
		return Level{}, loaderr.Locate(err, "", data, "fix match3 level YAML")
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return Level{}, fmt.Errorf("match3: trailing document")
	}
	if err := l.Validate(); err != nil {
		return Level{}, err
	}
	return l, nil
}

// Validate checks the level version, dimensions, limits, and cell count.
func (l Level) Validate() error {
	if l.Version != 1 {
		return fmt.Errorf("match3: unsupported level version %d", l.Version)
	}
	if l.Width < 3 || l.Height < 3 {
		return fmt.Errorf("match3: level dimensions must be at least 3")
	}
	if l.Moves < 1 || l.Goal < 1 {
		return fmt.Errorf("match3: moves and goal must be positive")
	}
	maxInt := int(^uint(0) >> 1)
	if l.Width > maxInt/l.Height {
		return fmt.Errorf("match3: level dimensions are too large")
	}
	if len(l.Cells) != l.Width*l.Height {
		return fmt.Errorf("match3: cells length %d, want %d", len(l.Cells), l.Width*l.Height)
	}
	return nil
}
