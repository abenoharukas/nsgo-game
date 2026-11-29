package liveops

import "time"

// LoadFunnel records ordered startup stages and emits one consent-gated load
// event when the session reaches its first playable stage.
type LoadFunnel struct {
	analytics *Analytics
	started   time.Time
	marks     map[string]time.Time
	emitted   bool
	now       func() time.Time
}

// NewLoadFunnel creates a load-funnel recorder.
func NewLoadFunnel(a *Analytics) *LoadFunnel {
	return &LoadFunnel{analytics: a, marks: make(map[string]time.Time), now: time.Now}
}

// Mark records a stage once. Repeated marks are ignored to keep a session's
// timings stable when a host retries a callback.
func (f *LoadFunnel) Mark(stage string) {
	if f == nil || stage == "" || f.emitted {
		return
	}
	if f.started.IsZero() {
		f.started = f.clock()
	}
	if _, ok := f.marks[stage]; !ok {
		f.marks[stage] = f.clock()
	}
}

func (f *LoadFunnel) clock() time.Time {
	if f.now != nil {
		return f.now()
	}
	return time.Now()
}

// Finish emits one load event containing stage durations in milliseconds.
func (f *LoadFunnel) Finish() bool {
	if f == nil || f.emitted {
		return false
	}
	f.Mark("playable")
	if f.analytics == nil {
		f.emitted = true
		return false
	}
	props := map[string]any{}
	for stage, t := range f.marks {
		props[stage+"Ms"] = t.Sub(f.started).Milliseconds()
	}
	ok := f.analytics.Track("load", props)
	if ok {
		f.emitted = true
	}
	return ok
}
