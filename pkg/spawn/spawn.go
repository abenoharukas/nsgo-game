// Package spawn is experimental: its API and documented formats may change in a minor release. See the API stability policy.
// schedules deterministic enemy spawn events from versioned YAML.
package spawn

import (
	"bytes"
	"fmt"
	"math"
	"sort"

	"github.com/nsgo-dev/game/pkg/random"
	"go.yaml.in/yaml/v3"
)

// CurrentVersion is the YAML spawn document version.
const CurrentVersion = 1

// Vec2 is a 2D position.
type Vec2 struct{ X, Y float64 }

// Rect is an axis-aligned view rectangle.
type Rect struct{ Min, Max Vec2 }

// Contains reports whether p lies inside r.
func (r Rect) Contains(p Vec2) bool {
	return p.X >= r.Min.X && p.X <= r.Max.X && p.Y >= r.Min.Y && p.Y <= r.Max.Y
}

// Document defines waves and the live-spawn cap.
type Document struct {
	Version int    `yaml:"version"`
	MaxLive int    `yaml:"maxLive"`
	Waves   []Wave `yaml:"waves"`
}

// Wave schedules groups at elapsed time At.
type Wave struct {
	At     float64 `yaml:"at"`
	Groups []Group `yaml:"groups"`
}

// Group describes repeated enemy spawns.
type Group struct {
	Enemy      string  `yaml:"enemy"`
	Count      int     `yaml:"count"`
	Interval   float64 `yaml:"interval,omitempty"`
	RingRadius float64 `yaml:"ringRadius,omitempty"`
}

// Spawn is one emitted enemy event.
type Spawn struct {
	Enemy    string
	Position Vec2
	Wave     int
}

// Parse decodes and validates a versioned spawn document.
func Parse(data []byte) (*Document, error) {
	var d Document
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return nil, err
	}
	if d.Version != CurrentVersion {
		return nil, fmt.Errorf("spawn: unsupported version %d", d.Version)
	}
	if err := Validate(&d); err != nil {
		return nil, err
	}
	return &d, nil
}

// Encode validates and writes a deterministic spawn document.
func (d *Document) Encode() ([]byte, error) {
	if err := Validate(d); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	if err := e.Encode(d); err != nil {
		return nil, err
	}
	e.Close()
	return b.Bytes(), nil
}

// Validate reports malformed wave and group values.
func Validate(d *Document) error {
	if d == nil || d.Version != CurrentVersion {
		return fmt.Errorf("spawn: version must be %d", CurrentVersion)
	}
	if d.MaxLive < 1 {
		return fmt.Errorf("spawn: maxLive must be positive")
	}
	for wi, w := range d.Waves {
		if w.At < 0 {
			return fmt.Errorf("spawn: wave %d at is negative", wi)
		}
		for gi, g := range w.Groups {
			if g.Enemy == "" || g.Count < 1 || g.Interval < 0 || g.RingRadius < 0 {
				return fmt.Errorf("spawn: wave %d group %d is invalid", wi, gi)
			}
		}
	}
	return nil
}

// Director advances waves and emits events without creating game entities.
type Director struct {
	doc     *Document
	stream  *random.Stream
	elapsed float64
	next    []int
	live    int
}

// NewDirector returns a deterministic director for doc and stream.
func NewDirector(doc *Document, stream *random.Stream) *Director {
	if doc == nil || stream == nil {
		panic("spawn: nil document or stream")
	}
	copyDoc := *doc
	copyDoc.Waves = append([]Wave(nil), doc.Waves...)
	sortWaves(&copyDoc)
	n := 0
	for _, w := range copyDoc.Waves {
		n += len(w.Groups)
	}
	return &Director{doc: &copyDoc, stream: stream, next: make([]int, n)}
}

// Live returns the number of currently live entities.
func (d *Director) Live() int { return d.live }

// SetLive updates the live-entity count used by the cap.
func (d *Director) SetLive(n int) {
	if n < 0 {
		n = 0
	}
	d.live = n
}

// Step advances elapsed time and emits due spawn events outside view.
func (d *Director) Step(dt float64, view Rect, target Vec2) []Spawn {
	if dt <= 0 {
		return nil
	}
	d.elapsed += dt
	out := []Spawn{}
	idx := 0
	for wi, w := range d.doc.Waves {
		if d.elapsed < w.At {
			idx += len(w.Groups)
			continue
		}
		for _, g := range w.Groups {
			k := d.next[idx]
			due := 1
			if g.Interval > 0 {
				due = int(math.Floor((d.elapsed-w.At)/g.Interval)) + 1
			}
			for k < g.Count && k < due && d.live+len(out) < d.doc.MaxLive {
				out = append(out, Spawn{Enemy: g.Enemy, Position: RingPosition(d.stream, target, view, g.RingRadius), Wave: wi})
				k++
			}
			d.next[idx] = k
			idx++
		}
	}
	return out
}

// RingPosition chooses a deterministic point outside view with margin radius.
func RingPosition(s *random.Stream, target Vec2, view Rect, margin float64) Vec2 {
	if margin < 0 {
		margin = 0
	}
	r := math.Hypot(view.Max.X-view.Min.X, view.Max.Y-view.Min.Y)/2 + margin
	a := s.Range(0, 2*math.Pi)
	return Vec2{target.X + math.Cos(a)*r, target.Y + math.Sin(a)*r}
}

// State returns replay-safe director state.
func (d *Director) State() State {
	return State{Elapsed: d.elapsed, Next: append([]int(nil), d.next...), Live: d.live, Random: d.stream.State()}
}

// State is a serializable director snapshot.
type State struct {
	Elapsed float64      `yaml:"elapsed"`
	Next    []int        `yaml:"next"`
	Live    int          `yaml:"live"`
	Random  random.State `yaml:"random"`
}

// SetState restores a director snapshot.
func (d *Director) SetState(s State) {
	d.elapsed = s.Elapsed
	d.next = make([]int, len(d.next))
	copy(d.next, s.Next)
	d.live = s.Live
	d.stream.SetState(s.Random)
}
func sortWaves(d *Document) {
	sort.SliceStable(d.Waves, func(i, j int) bool { return d.Waves[i].At < d.Waves[j].At })
}
