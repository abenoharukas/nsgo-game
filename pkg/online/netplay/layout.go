package netplay

// SyncMode controls when a replicated field is sent.
// SyncMode controls when a replicated field is sent.
type SyncMode uint8

const (
	SyncAlways SyncMode = iota
	SyncOnChange
	SyncSpawn
	SyncNever
)

// InterpolationMode controls client interpolation for a field.
// InterpolationMode controls how a client interpolates a replicated field.
type InterpolationMode uint8

const (
	InterpolateStep InterpolationMode = iota
	InterpolateLinear
	InterpolateSlerp
	InterpolateAngle
)

// FieldLayout describes one named replicated field.
// FieldLayout describes one named replicated field.
type FieldLayout struct {
	Name        string
	Type        string
	Sync        SyncMode
	Interpolate InterpolationMode
	Every       uint32
}

// EntityLayout describes a generated entity state layout.
// EntityLayout describes a generated entity state layout.
type EntityLayout struct {
	Kind   uint32
	Name   string
	Fields []FieldLayout
}
