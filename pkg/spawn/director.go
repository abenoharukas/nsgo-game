// Package spawn provides deterministic timeline-driven spawn scheduling.
package spawn

import "time"

type Group struct {
	Kind     string
	Count    int
	Interval time.Duration
}
type Wave struct {
	At     time.Duration
	Groups []Group
}
type Event struct {
	Wave  int
	Kind  string
	Index int
}
type Director struct {
	Waves   []Wave
	elapsed time.Duration
	wave    int
	group   int
	sent    int
	next    time.Duration
}

func (d *Director) Step(dt time.Duration) []Event {
	if dt < 0 {
		return nil
	}
	d.elapsed += dt
	var out []Event
	for d.wave < len(d.Waves) {
		w := d.Waves[d.wave]
		if d.elapsed < w.At {
			break
		}
		if d.group >= len(w.Groups) {
			d.wave++
			d.group = 0
			d.sent = 0
			d.next = 0
			continue
		}
		g := w.Groups[d.group]
		if d.sent >= g.Count {
			d.group++
			d.sent = 0
			d.next = 0
			continue
		}
		if d.next > d.elapsed {
			break
		}
		out = append(out, Event{Wave: d.wave, Kind: g.Kind, Index: d.sent})
		d.sent++
		d.next = d.elapsed + g.Interval
	}
	return out
}

func (d *Director) Reset() { d.elapsed = 0; d.wave = 0; d.group = 0; d.sent = 0; d.next = 0 }
