package resource

import (
	"fmt"
	"github.com/nsgo-dev/game/pkg/loaderr"
	"io/fs"
)

// Sound describes a deterministic randomized sound cue and optional 3D attenuation.
type Sound struct {
	Header   `yaml:",inline"`
	Name     string         `yaml:"name,omitempty"`
	Bus      string         `yaml:"bus,omitempty"`
	Limit    int            `yaml:"limit,omitempty"`
	Mode     string         `yaml:"mode,omitempty"`
	Pitch    [2]float32     `yaml:"pitch,omitempty"`
	Volume   [2]float32     `yaml:"volume,omitempty"`
	Variants []SoundVariant `yaml:"variants"`
	Spatial  *SoundSpatial  `yaml:"spatial,omitempty"`
}
type SoundVariant struct {
	Source string  `yaml:"source"`
	Weight float32 `yaml:"weight,omitempty"`
}
type SoundSpatial struct {
	Near    float32    `yaml:"near,omitempty"`
	Far     float32    `yaml:"far,omitempty"`
	Rolloff string     `yaml:"rolloff,omitempty"`
	Cone    *SoundCone `yaml:"cone,omitempty"`
}
type SoundCone struct {
	Inner     float32 `yaml:"inner,omitempty"`
	Outer     float32 `yaml:"outer,omitempty"`
	OuterGain float32 `yaml:"outerGain,omitempty"`
}

func (s *Sound) Kind() Kind { return KindSound }
func (s *Sound) Validate() error {
	if s == nil {
		return loaderr.Errorf("", "provide sound", "resource: nil sound")
	}
	if err := s.Header.validate(KindSound); err != nil {
		return err
	}
	if s.Limit < 0 || s.Pitch[0] < 0 || s.Pitch[1] < s.Pitch[0] || s.Volume[0] < 0 || s.Volume[1] < s.Volume[0] {
		return fmt.Errorf("resource: sound ranges are invalid")
	}
	for i, v := range s.Variants {
		if !fs.ValidPath(v.Source) || v.Source == "." || v.Weight < 0 {
			return fmt.Errorf("resource: sound variant %d is invalid", i)
		}
	}
	if s.Mode != "" && s.Mode != "random" && s.Mode != "randomNoRepeat" && s.Mode != "sequential" {
		return fmt.Errorf("resource: sound mode %q is invalid", s.Mode)
	}
	if s.Spatial != nil && (s.Spatial.Near < 0 || s.Spatial.Far < s.Spatial.Near) {
		return fmt.Errorf("resource: sound spatial range is invalid")
	}
	return nil
}
