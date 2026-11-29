package save

import (
	"encoding/json"
	"fmt"
	"sort"
)

// MigrationRegistry is a validated set of adjacent save migrations.
type MigrationRegistry struct{ steps map[int]Migration }

// NewMigrationRegistry builds a registry from migrations keyed by their source version.
func NewMigrationRegistry(m map[int]Migration) (*MigrationRegistry, error) {
	r := &MigrationRegistry{steps: map[int]Migration{}}
	for v, fn := range m {
		if v < 1 || fn == nil {
			return nil, fmt.Errorf("save: invalid migration from version %d", v)
		}
		r.steps[v] = fn
	}
	return r, nil
}

// Plan returns the source versions needed to move from from to to.
func (r *MigrationRegistry) Plan(from, to int) ([]int, error) {
	if from < 1 || to < from {
		return nil, fmt.Errorf("save: invalid migration range %d to %d", from, to)
	}
	out := make([]int, 0, to-from)
	for v := from; v < to; v++ {
		if r == nil || r.steps[v] == nil {
			return nil, fmt.Errorf("%w: %d to %d", ErrMissingMigration, v, v+1)
		}
		out = append(out, v)
	}
	return out, nil
}

// Apply runs the planned adjacent migrations in ascending version order.
func (r *MigrationRegistry) Apply(data json.RawMessage, from, to int) (json.RawMessage, error) {
	if !json.Valid(data) {
		return nil, fmt.Errorf("save: migration input is invalid JSON")
	}
	plan, err := r.Plan(from, to)
	if err != nil {
		return nil, err
	}
	cur := append(json.RawMessage(nil), data...)
	for _, v := range plan {
		cur, err = r.steps[v](cur)
		if err != nil {
			return nil, fmt.Errorf("save: migration %d to %d: %w", v, v+1, err)
		}
		if !json.Valid(cur) {
			return nil, fmt.Errorf("save: migration %d to %d returned invalid JSON", v, v+1)
		}
	}
	return cur, nil
}

// Versions returns registered source versions in ascending order.
func (r *MigrationRegistry) Versions() []int {
	if r == nil {
		return nil
	}
	out := make([]int, 0, len(r.steps))
	for v := range r.steps {
		out = append(out, v)
	}
	sort.Ints(out)
	return out
}
