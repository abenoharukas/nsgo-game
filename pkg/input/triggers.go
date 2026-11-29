package input

import "fmt"

// TriggerKind names the step-based action trigger a binding may request.
type TriggerKind string

const (
	TriggerHold      TriggerKind = "hold"
	TriggerTap       TriggerKind = "tap"
	TriggerDoubleTap TriggerKind = "doubleTap"
	TriggerChord     TriggerKind = "chord"
	TriggerRepeat    TriggerKind = "repeat"
)

// TriggerSpec is the serializable trigger portion of a binding. Gesture
// recognition remains platform-neutral and callers can validate configs before
// installing their own step adapter.
type TriggerSpec struct {
	Kind           TriggerKind `yaml:"kind"`
	TimeMillis     int         `yaml:"time,omitempty"`
	IntervalMillis int         `yaml:"interval,omitempty"`
	With           string      `yaml:"with,omitempty"`
}

// Validate checks trigger vocabulary and duration fields.
func (t TriggerSpec) Validate() error {
	switch t.Kind {
	case TriggerHold, TriggerTap, TriggerDoubleTap, TriggerChord, TriggerRepeat:
	default:
		return fmt.Errorf("input: unknown trigger %q", t.Kind)
	}
	if t.TimeMillis < 0 || t.IntervalMillis < 0 {
		return fmt.Errorf("input: trigger durations cannot be negative")
	}
	if t.Kind == TriggerChord && t.With == "" {
		return fmt.Errorf("input: chord trigger requires with")
	}
	if t.Kind == TriggerRepeat && t.IntervalMillis <= 0 {
		return fmt.Errorf("input: repeat trigger requires a positive interval")
	}
	return nil
}
