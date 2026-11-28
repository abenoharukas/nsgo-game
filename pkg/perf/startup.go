// Package perf provides small release-safe performance measurements.
package perf

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// Startup records elapsed startup milestones from construction.
type Startup struct {
	clock                            func() time.Time
	started                          time.Time
	firstUpdate, firstDraw, playable time.Time
}

// LoadStartupBudget reads a strict JSON startup budget file.
func LoadStartupBudget(path string) (StartupBudget, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return StartupBudget{}, fmt.Errorf("perf: read startup budget: %w", err)
	}
	var b StartupBudget
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&b); err != nil {
		return StartupBudget{}, fmt.Errorf("perf: decode startup budget: %w", err)
	}
	if b.FirstUpdateMS < 0 || b.FirstDrawMS < 0 || b.PlayableMS < 0 {
		return StartupBudget{}, fmt.Errorf("perf: startup budget values must be non-negative")
	}
	return b, nil
}

// NewStartup starts a startup measurement. A nil clock uses time.Now.
func NewStartup(clock func() time.Time) *Startup {
	if clock == nil {
		clock = time.Now
	}
	return &Startup{clock: clock, started: clock()}
}
func (s *Startup) mark(dst *time.Time) {
	if s != nil && dst.IsZero() {
		*dst = s.clock()
	}
}

// MarkFirstUpdate records the first fixed-loop update.
func (s *Startup) MarkFirstUpdate() { s.mark(&s.firstUpdate) }

// MarkFirstDraw records the first rendered frame.
func (s *Startup) MarkFirstDraw() { s.mark(&s.firstDraw) }

// MarkPlayable records when the first scene accepts input.
func (s *Startup) MarkPlayable() { s.mark(&s.playable) }

// Snapshot is the elapsed startup milestone summary in milliseconds.
type StartupSummary struct {
	FirstUpdateMS float64 `json:"firstUpdateMs"`
	FirstDrawMS   float64 `json:"firstDrawMs"`
	PlayableMS    float64 `json:"playableMs"`
}

func (s *Startup) Snapshot() StartupSummary {
	if s == nil {
		return StartupSummary{}
	}
	elapsed := func(t time.Time) float64 {
		if t.IsZero() {
			return 0
		}
		return t.Sub(s.started).Seconds() * 1000
	}
	return StartupSummary{elapsed(s.firstUpdate), elapsed(s.firstDraw), elapsed(s.playable)}
}

// StartupBudget contains maximum acceptable startup milestones in milliseconds. Zero leaves a limit unset.
type StartupBudget struct {
	FirstUpdateMS float64 `json:"firstUpdateMs"`
	FirstDrawMS   float64 `json:"firstDrawMs"`
	PlayableMS    float64 `json:"playableMs"`
}

func (b StartupBudget) Check(g StartupSummary) error {
	for _, v := range []struct {
		n        string
		got, lim float64
	}{{"firstUpdateMs", g.FirstUpdateMS, b.FirstUpdateMS}, {"firstDrawMs", g.FirstDrawMS, b.FirstDrawMS}, {"playableMs", g.PlayableMS, b.PlayableMS}} {
		if v.lim > 0 && v.got > v.lim {
			return fmt.Errorf("perf: %s %.1fms exceeds budget %.1fms", v.n, v.got, v.lim)
		}
	}
	return nil
}
func (b StartupBudget) MarshalJSON() ([]byte, error) {
	type alias StartupBudget
	return json.Marshal(alias(b))
}
