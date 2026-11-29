package entities_test

import (
	"testing"

	"github.com/nsgo-dev/game/pkg/entities"
)

type qA struct{ V int }
type qB struct{ V int }
type qC struct{ V int }
type qD struct{ V int }

// wideWorld spawns n entities; every entity has qA, every second one qB, every third one qC and every fifth one qD, so the intersection is the multiples of 30 and each store has a different size.
func wideWorld(n int) (*entities.World, []entities.Entity) {
	w := entities.NewWorld()
	all := make([]entities.Entity, n)
	for i := range all {
		e := w.Spawn()
		all[i] = e
		entities.Set(w, e, qA{i})
		if i%2 == 0 {
			entities.Set(w, e, qB{i})
		}
		if i%3 == 0 {
			entities.Set(w, e, qC{i})
		}
		if i%5 == 0 {
			entities.Set(w, e, qD{i})
		}
	}
	return w, all
}

func TestEach4IntersectionOrder(t *testing.T) {
	w, all := wideWorld(120)
	want := []entities.Entity{all[0], all[30], all[60], all[90]}
	collect := func(name string, each func(fn func(entities.Entity, int) bool)) {
		t.Helper()
		var got []entities.Entity
		each(func(e entities.Entity, v int) bool {
			if all[v] != e {
				t.Fatalf("%s: entity %v handed components of %v", name, e, all[v])
			}
			got = append(got, e)
			return true
		})
		if len(got) != len(want) {
			t.Fatalf("%s: got %v, want %v", name, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("%s: got %v, want %v", name, got, want)
			}
		}
	}
	// Each permutation puts the smallest store (qD) in a different position, so every driver branch runs.
	collect("Each4[A,B,C,D]", func(fn func(entities.Entity, int) bool) {
		entities.Each4[qA, qB, qC, qD](w, func(e entities.Entity, a *qA, b *qB, c *qC, d *qD) bool {
			if a.V != b.V || a.V != c.V || a.V != d.V {
				t.Fatalf("mismatched components %v %v %v %v", a, b, c, d)
			}
			return fn(e, a.V)
		})
	})
	collect("Each4[D,A,B,C]", func(fn func(entities.Entity, int) bool) {
		entities.Each4[qD, qA, qB, qC](w, func(e entities.Entity, d *qD, _ *qA, _ *qB, _ *qC) bool { return fn(e, d.V) })
	})
	collect("Each4[A,D,B,C]", func(fn func(entities.Entity, int) bool) {
		entities.Each4[qA, qD, qB, qC](w, func(e entities.Entity, _ *qA, d *qD, _ *qB, _ *qC) bool { return fn(e, d.V) })
	})
	collect("Each4[A,B,D,C]", func(fn func(entities.Entity, int) bool) {
		entities.Each4[qA, qB, qD, qC](w, func(e entities.Entity, _ *qA, _ *qB, d *qD, _ *qC) bool { return fn(e, d.V) })
	})

	stopped := 0
	entities.Each4[qA, qB, qC, qD](w, func(entities.Entity, *qA, *qB, *qC, *qD) bool {
		stopped++
		return false
	})
	if stopped != 1 {
		t.Fatalf("early stop visited %d entities, want 1", stopped)
	}

	type absent struct{}
	entities.Each4[qA, qB, qC, absent](w, func(entities.Entity, *qA, *qB, *qC, *absent) bool {
		t.Fatal("visited an entity without a component that has no store")
		return false
	})
}

func TestEach4DestroyVisitedEntity(t *testing.T) {
	w, _ := wideWorld(120)
	visited := 0
	entities.Each4[qA, qB, qC, qD](w, func(e entities.Entity, _ *qA, _ *qB, _ *qC, _ *qD) bool {
		visited++
		w.Destroy(e)
		return true
	})
	if visited != 4 {
		t.Fatalf("visited %d entities while destroying them, want 4", visited)
	}
	entities.Each4[qA, qB, qC, qD](w, func(e entities.Entity, _ *qA, _ *qB, _ *qC, _ *qD) bool {
		t.Fatalf("entity %v survived destruction", e)
		return false
	})
}

func TestEach4ZeroAllocs(t *testing.T) {
	w, _ := wideWorld(120)
	var sum int
	if a := testing.AllocsPerRun(100, func() {
		entities.Each4[qA, qB, qC, qD](w, func(_ entities.Entity, a *qA, b *qB, c *qC, d *qD) bool {
			sum += a.V + b.V + c.V + d.V
			return true
		})
	}); a != 0 {
		t.Fatalf("Each4 allocated %.1f times/run, want 0", a)
	}
	_ = sum
}

func BenchmarkEach4(b *testing.B) {
	w, _ := wideWorld(10000)
	b.ReportAllocs()
	var sum int
	for b.Loop() {
		entities.Each4[qA, qB, qC, qD](w, func(_ entities.Entity, a *qA, b *qB, c *qC, d *qD) bool {
			sum += a.V + b.V + c.V + d.V
			return true
		})
	}
	_ = sum
}

// BenchmarkEach3PlusGet is the pattern Each4 replaces: a three-component query with a sparse Get for the fourth component.
func BenchmarkEach3PlusGet(b *testing.B) {
	w, _ := wideWorld(10000)
	b.ReportAllocs()
	var sum int
	for b.Loop() {
		entities.Each3[qA, qB, qC](w, func(e entities.Entity, a *qA, b *qB, c *qC) bool {
			if d, ok := entities.Get[qD](w, e); ok {
				sum += a.V + b.V + c.V + d.V
			}
			return true
		})
	}
	_ = sum
}
