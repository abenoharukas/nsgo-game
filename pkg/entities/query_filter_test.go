package entities_test

import (
	"github.com/nsgo-dev/game/pkg/entities"
	"testing"
)

func TestEach1WithoutSkipsExcludedComponents(t *testing.T) {
	w := entities.NewWorld()
	a := w.Spawn()
	b := w.Spawn()
	entities.Set(w, a, 1)
	entities.Set(w, b, 2)
	entities.Set(w, b, struct{ Dead bool }{true})
	var got []entities.Entity
	entities.Each1Without[int, struct{ Dead bool }](w, func(e entities.Entity, _ *int) bool { got = append(got, e); return true })
	if len(got) != 1 || got[0] != a {
		t.Fatalf("got %v, want [%v]", got, a)
	}
}
