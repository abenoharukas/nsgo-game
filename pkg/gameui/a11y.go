package gameui

type AccessibleRole uint8

const (
	AccessibleGroup AccessibleRole = iota
	AccessibleLabel
	AccessibleButton
	AccessibleCheckbox
	AccessibleSlider
	AccessibleListItem
)

type AccessibleNode struct {
	Role                      AccessibleRole
	Name, Description, Value  string
	Checked, Selected, Hidden bool
}

func (n AccessibleNode) Accessible() bool {
	return !n.Hidden && (n.Role == AccessibleLabel || n.Role == AccessibleGroup || n.Name != "")
}
func (n AccessibleNode) RequiresName() bool {
	return !n.Hidden && n.Role != AccessibleLabel && n.Name == ""
}
