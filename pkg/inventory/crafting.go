package inventory

import "errors"

// Recipe exchanges input stacks for output stacks atomically.
type Recipe struct {
	// ID is the stable recipe identifier.
	ID string `yaml:"id"`
	// Inputs are the item stacks consumed by the recipe.
	Inputs []Stack `yaml:"inputs"`
	// Outputs are the item stacks produced by the recipe.
	Outputs []Stack `yaml:"outputs"`
}

// Craft validates and applies one recipe. On any error the container remains
// unchanged, including when outputs do not fit after inputs are removed.
func Craft(c *Container, r Recipe) error {
	if c == nil || c.catalog == nil {
		return errors.New("inventory: nil container")
	}
	if r.ID == "" || len(r.Inputs) == 0 || len(r.Outputs) == 0 {
		return errors.New("inventory: recipe needs an id, inputs, and outputs")
	}
	copy := *c
	copy.slots = append([]Stack(nil), c.slots...)
	for _, in := range r.Inputs {
		if in.Empty() || !copy.catalog.Has(in.Item) {
			return ErrUnknownItem
		}
		if err := copy.Remove(in.Item, in.Count); err != nil {
			return err
		}
	}
	for _, out := range r.Outputs {
		if out.Empty() || !copy.catalog.Has(out.Item) {
			return ErrUnknownItem
		}
		if remaining, err := copy.Add(out.Item, out.Count); err != nil {
			return err
		} else if remaining != 0 {
			return ErrFull
		}
	}
	c.slots = copy.slots
	return nil
}
