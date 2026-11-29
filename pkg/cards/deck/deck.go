// Package deck provides deterministic draw, hand, discard, and exhaust piles.
package deck

import (
	"errors"
	"fmt"
	"github.com/nsgo-dev/game/pkg/random"
)

type Card struct {
	ID       string
	Cost     int
	Keywords map[string]bool
}
type Deck struct {
	draw, hand, discard, exhaust []Card
	limit                        int
	rng                          *random.Stream
}

func New(cards []Card, seed uint64, handLimit int) *Deck {
	d := &Deck{draw: append([]Card(nil), cards...), limit: handLimit, rng: random.New(seed)}
	d.shuffle()
	return d
}
func (d *Deck) shuffle() {
	for i := len(d.draw) - 1; i > 0; i-- {
		j := d.rng.Intn(i + 1)
		d.draw[i], d.draw[j] = d.draw[j], d.draw[i]
	}
}
func (d *Deck) Draw(n int) []Card {
	if n < 0 {
		return nil
	}
	out := make([]Card, 0, n)
	for len(out) < n && len(d.hand) < d.limit {
		if len(d.draw) == 0 {
			if len(d.discard) == 0 {
				break
			}
			d.draw = append(d.draw, d.discard...)
			d.discard = nil
			d.shuffle()
		}
		c := d.draw[len(d.draw)-1]
		d.draw = d.draw[:len(d.draw)-1]
		d.hand = append(d.hand, c)
		out = append(out, c)
	}
	return out
}
func (d *Deck) Discard(id string) error { return d.move(id, &d.discard, false) }
func (d *Deck) Exhaust(id string) error { return d.move(id, &d.exhaust, true) }
func (d *Deck) move(id string, dst *[]Card, ethereal bool) error {
	for i, c := range d.hand {
		if c.ID == id {
			d.hand = append(d.hand[:i], d.hand[i+1:]...)
			if !ethereal {
				*dst = append(*dst, c)
			}
			return nil
		}
	}
	return fmt.Errorf("deck: card %q is not in hand", id)
}
func (d *Deck) EndTurn() {
	kept := d.hand[:0]
	for _, c := range d.hand {
		if c.Keywords["retain"] {
			kept = append(kept, c)
		} else if c.Keywords["ethereal"] {
			d.exhaust = append(d.exhaust, c)
		} else {
			d.discard = append(d.discard, c)
		}
	}
	d.hand = kept
}
func (d *Deck) Hand() []Card { return append([]Card(nil), d.hand...) }
func (d *Deck) Piles() (draw, discard, exhaust []Card) {
	return append([]Card(nil), d.draw...), append([]Card(nil), d.discard...), append([]Card(nil), d.exhaust...)
}

var ErrEmpty = errors.New("deck: no cards available")
