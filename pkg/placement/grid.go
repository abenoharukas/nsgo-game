// Package placement provides deterministic square-grid footprint placement.
package placement

import "fmt"

type Cell struct{ X, Y int }
type Footprint struct {
	ID    string
	Cells []Cell
}
type Grid[T comparable] struct {
	Width, Height int
	cells         map[Cell]T
}
type Failure struct {
	Cell   Cell
	Reason string
}

func New[T comparable](width, height int) *Grid[T] {
	return &Grid[T]{Width: width, Height: height, cells: make(map[Cell]T)}
}

func (g *Grid[T]) CanPlace(f Footprint, at Cell) []Failure {
	if g == nil {
		return []Failure{{Cell: at, Reason: "nil grid"}}
	}
	var out []Failure
	seen := make(map[Cell]struct{}, len(f.Cells))
	if len(f.Cells) == 0 {
		return []Failure{{Cell: at, Reason: "empty footprint"}}
	}
	for _, rel := range f.Cells {
		c := Cell{at.X + rel.X, at.Y + rel.Y}
		if _, duplicate := seen[c]; duplicate {
			out = append(out, Failure{c, "duplicate footprint cell"})
		} else if c.X < 0 || c.Y < 0 || c.X >= g.Width || c.Y >= g.Height {
			out = append(out, Failure{c, "outside grid"})
		} else if _, ok := g.cells[c]; ok {
			out = append(out, Failure{c, "occupied"})
		}
		seen[c] = struct{}{}
	}
	return out
}

func (g *Grid[T]) Place(f Footprint, at Cell, value T) error {
	if bad := g.CanPlace(f, at); len(bad) > 0 {
		return fmt.Errorf("placement: cannot place %q at (%d,%d): %s", f.ID, at.X, at.Y, bad[0].Reason)
	}
	for _, r := range f.Cells {
		g.cells[Cell{at.X + r.X, at.Y + r.Y}] = value
	}
	return nil
}
func (g *Grid[T]) Remove(f Footprint, at Cell) {
	if g == nil {
		return
	}
	for _, r := range f.Cells {
		delete(g.cells, Cell{at.X + r.X, at.Y + r.Y})
	}
}
func (g *Grid[T]) At(c Cell) (T, bool) {
	if g == nil {
		var zero T
		return zero, false
	}
	v, ok := g.cells[c]
	return v, ok
}

// Rotate rotates a footprint clockwise in 90-degree increments around its origin.
func Rotate(f Footprint, quarterTurns int) Footprint {
	n := ((quarterTurns % 4) + 4) % 4
	out := Footprint{ID: f.ID, Cells: append([]Cell(nil), f.Cells...)}
	for range n {
		for i, c := range out.Cells {
			out.Cells[i] = Cell{-c.Y, c.X}
		}
	}
	return out
}
