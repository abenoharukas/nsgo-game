package gameui

import "github.com/nsgo-dev/nsgo/core"

// MenuItem is an actionable or separator row in a popup menu.
type MenuItem struct {
	ID        string
	Text      string
	Disabled  bool
	Separator bool
	Checked   bool
	Submenu   *Menu
}

// Menu is a deterministic ordered popup menu model.
type Menu struct{ Items []MenuItem }

// NextEnabled returns the next enabled item, wrapping around and skipping separators.
func (m Menu) NextEnabled(index, step int) int {
	if len(m.Items) == 0 {
		return -1
	}
	if step == 0 {
		step = 1
	}
	i := index
	for n := 0; n < len(m.Items); n++ {
		i = (i + step + len(m.Items)) % len(m.Items)
		if !m.Items[i].Disabled && !m.Items[i].Separator {
			return i
		}
	}
	return -1
}

// Selectable reports whether index can be activated.
func (m Menu) Selectable(index int) bool {
	return index >= 0 && index < len(m.Items) && !m.Items[index].Disabled && !m.Items[index].Separator && m.Items[index].ID != ""
}

// MenuPlacement describes a popup rectangle constrained to a safe area.
type MenuPlacement struct {
	Bounds core.Bounds
	Sheet  bool
}

// PlaceMenu places a popup below owner, flipping above or clamping inside safe.
func PlaceMenu(owner, safe core.Bounds, width, height core.Points) MenuPlacement {
	if width > safe.Size.Width {
		width = safe.Size.Width
	}
	if height > safe.Size.Height {
		height = safe.Size.Height
	}
	x := owner.Origin.X
	if x+width > safe.Origin.X+safe.Size.Width {
		x = safe.Origin.X + safe.Size.Width - width
	}
	if x < safe.Origin.X {
		x = safe.Origin.X
	}
	y := owner.Origin.Y + owner.Size.Height
	sheet := false
	if y+height > safe.Origin.Y+safe.Size.Height {
		y = owner.Origin.Y - height
	}
	if y < safe.Origin.Y {
		y = safe.Origin.Y
		sheet = true
	}
	return MenuPlacement{Bounds: core.Bounds{Origin: core.Point{X: x, Y: y}, Size: core.Size{Width: width, Height: height}}, Sheet: sheet}
}
