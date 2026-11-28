package gameui

import "github.com/nsgo-dev/game/pkg/text"

// RichLabel is a lightweight rich-markup model with clickable link spans.
type RichLabel struct {
	Markup string
	OnLink func(string)
	Links  []text.RichLink
}

// Parse updates link spans from Markup.
func (r *RichLabel) Parse() {
	if r != nil {
		r.Links = text.ParseRichLinks(r.Markup)
	}
}

// Activate invokes OnLink for a link index.
func (r *RichLabel) Activate(index int) {
	if r == nil || index < 0 || index >= len(r.Links) || r.OnLink == nil {
		return
	}
	r.OnLink(r.Links[index].ID)
}
