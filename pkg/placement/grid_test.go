package placement_test

import (
	"github.com/nsgo-dev/game/pkg/placement"
	"testing"
)

func TestRotatedFootprintAndOccupancy(t *testing.T) {
	f := placement.Footprint{ID: "L", Cells: []placement.Cell{{0, 0}, {0, 1}, {1, 0}}}
	g := placement.New[string](3, 3)
	if err := g.Place(placement.Rotate(f, 1), placement.Cell{1, 1}, "house"); err != nil {
		t.Fatal(err)
	}
	if _, ok := g.At(placement.Cell{1, 1}); !ok {
		t.Fatal("placed cell missing")
	}
	if err := g.Place(f, placement.Cell{1, 1}, "other"); err == nil {
		t.Fatal("overlap accepted")
	}
}

func TestNilGridOperationsAreSafe(t *testing.T) {
	var g *placement.Grid[string]
	f := placement.Footprint{ID: "cell", Cells: []placement.Cell{{0, 0}}}
	if got := g.CanPlace(f, placement.Cell{}); len(got) != 1 || got[0].Reason != "nil grid" {
		t.Fatalf("CanPlace(nil) = %#v", got)
	}
	if _, ok := g.At(placement.Cell{}); ok {
		t.Fatal("At(nil) reported a value")
	}
	g.Remove(f, placement.Cell{})
}

func TestDuplicateFootprintCellsAreRejected(t *testing.T) {
	g := placement.New[int](3, 3)
	if got := g.CanPlace(placement.Footprint{ID: "bad", Cells: []placement.Cell{{0, 0}, {0, 0}}}, placement.Cell{}); len(got) != 1 || got[0].Reason != "duplicate footprint cell" {
		t.Fatalf("duplicate footprint failures = %+v", got)
	}
}
