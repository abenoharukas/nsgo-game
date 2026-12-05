package sceneformat

import (
	"fmt"
	"github.com/nsgo-dev/nsgo/core"
)

type SmokeBoundary string

const (
	SmokeBoundaryClosed SmokeBoundary = "closed"
	SmokeBoundaryOpen   SmokeBoundary = "open"
)

type SmokeSourceShape string

const (
	SmokeSourceSphere SmokeSourceShape = "sphere"
	SmokeSourceBox    SmokeSourceShape = "box"
)

type SmokeSourceDoc struct {
	Object      string           `yaml:"object"`
	Shape       SmokeSourceShape `yaml:"shape,omitempty" schema:"enum=sphere|box"`
	Rate        float32          `yaml:"rate,omitempty" schema:"minimum=0"`
	Temperature float32          `yaml:"temperature,omitempty"`
	Velocity    [3]float32       `yaml:"velocity,omitempty,flow"`
	Start       float32          `yaml:"start,omitempty"`
	End         float32          `yaml:"end,omitempty"`
}
type SmokeFireDoc struct {
	Ignition     float32  `yaml:"ignition,omitempty"`
	EmissionRamp []string `yaml:"emissionRamp,omitempty,flow"`
}
type SmokeDomainDoc struct {
	Resolution   int              `yaml:"resolution,omitempty" schema:"minimum=2"`
	StepRate     float32          `yaml:"stepRate,omitempty" schema:"minimum=0"`
	Substeps     int              `yaml:"substeps,omitempty" schema:"minimum=1"`
	Seed         int64            `yaml:"seed,omitempty"`
	Boundary     SmokeBoundary    `yaml:"boundary,omitempty" schema:"enum=closed|open"`
	Buoyancy     float32          `yaml:"buoyancy,omitempty"`
	HeatBuoyancy float32          `yaml:"heatBuoyancy,omitempty"`
	Vorticity    float32          `yaml:"vorticity,omitempty"`
	Dissipation  float32          `yaml:"dissipation,omitempty"`
	Cooling      float32          `yaml:"cooling,omitempty"`
	Density      float32          `yaml:"density,omitempty"`
	Color        string           `yaml:"color,omitempty"`
	Anisotropy   float32          `yaml:"anisotropy,omitempty"`
	Fire         *SmokeFireDoc    `yaml:"fire,omitempty"`
	Sources      []SmokeSourceDoc `yaml:"sources,omitempty"`
}

func (s *SmokeDomainDoc) Clone() *SmokeDomainDoc {
	if s == nil {
		return nil
	}
	o := *s
	o.Sources = append([]SmokeSourceDoc(nil), s.Sources...)
	if s.Fire != nil {
		f := *s.Fire
		f.EmissionRamp = append([]string(nil), s.Fire.EmissionRamp...)
		o.Fire = &f
	}
	return &o
}
func validateSmokeDomain(version int, p []string, where string, s *SmokeDomainDoc, objectIDs map[string]bool) error {
	if s == nil {
		return nil
	}
	fp := at(p, "smokeDomain")
	if version < 4 {
		return fieldErr(fp, "sceneformat: %s: smokeDomain needs version 4, not %d", where, version)
	}
	if s.Resolution < 2 || s.Resolution > 128 {
		return fieldErr(at(fp, "resolution"), "sceneformat: %s smokeDomain resolution must be 2..128", where)
	}
	if s.Resolution > 0 && s.Resolution*s.Resolution*s.Resolution > 1<<21 {
		return fieldErr(at(fp, "resolution"), "sceneformat: %s smokeDomain cell count exceeds 2^21", where)
	}
	if s.StepRate < 0 || !isFinite(s.StepRate) {
		return fieldErr(at(fp, "stepRate"), "sceneformat: %s smokeDomain stepRate must be finite and non-negative", where)
	}
	if s.Substeps < 0 {
		return fieldErr(at(fp, "substeps"), "sceneformat: %s smokeDomain substeps must be non-negative", where)
	}
	if s.Boundary != "" && s.Boundary != SmokeBoundaryOpen && s.Boundary != SmokeBoundaryClosed {
		return fieldErr(at(fp, "boundary"), "sceneformat: %s smokeDomain boundary is invalid", where)
	}
	for _, v := range []struct {
		n string
		v float32
	}{{"buoyancy", s.Buoyancy}, {"heatBuoyancy", s.HeatBuoyancy}, {"vorticity", s.Vorticity}, {"dissipation", s.Dissipation}, {"cooling", s.Cooling}, {"density", s.Density}, {"anisotropy", s.Anisotropy}} {
		if !isFinite(v.v) || v.v < 0 {
			return fieldErr(at(fp, v.n), "sceneformat: %s smokeDomain %s must be finite and non-negative", where, v.n)
		}
	}
	if s.Color != "" {
		if _, e := core.ParseColor(s.Color); e != nil {
			return fieldErr(at(fp, "color"), "sceneformat: %s smokeDomain color: %w", where, e)
		}
	}
	for i, src := range s.Sources {
		sp := at(fp, "sources", fmt.Sprint(i))
		if objectIDs != nil && !objectIDs[src.Object] {
			return fieldErr(at(sp, "object"), "sceneformat: %s smokeDomain source object %q not found", where, src.Object)
		}
		if src.Shape != "" && src.Shape != SmokeSourceSphere && src.Shape != SmokeSourceBox {
			return fieldErr(at(sp, "shape"), "sceneformat: %s smokeDomain source shape invalid", where)
		}
		if src.Rate < 0 || !isFinite(src.Rate) {
			return fieldErr(at(sp, "rate"), "sceneformat: %s smokeDomain source rate invalid", where)
		}
	}
	if s.Fire != nil {
		for i, c := range s.Fire.EmissionRamp {
			if _, e := core.ParseColor(c); e != nil {
				return fieldErr(at(fp, "fire", "emissionRamp", fmt.Sprint(i)), "sceneformat: %s smokeDomain emission color: %w", where, e)
			}
		}
	}
	return nil
}
func CheckObjectSmokeDomain(o *ObjectDoc) error {
	if o == nil {
		return nil
	}
	return validateSmokeDomain(CurrentVersion, nil, fmt.Sprintf("object %q", o.ID), o.SmokeDomain, nil)
}
