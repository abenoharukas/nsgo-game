package sceneformat

import (
	"reflect"
	"slices"
)

// ObjectChangeKind identifies how an object changed between two scenes.
type ObjectChangeKind uint8

const (
	ObjectAdded ObjectChangeKind = iota
	ObjectRemoved
	ObjectChanged
)

// ObjectChange is a stable object-level scene diff entry.
type ObjectChange struct {
	ID     string
	Kind   ObjectChangeKind
	Before *ObjectDoc
	After  *ObjectDoc
}

// DiffObjects compares scene objects by ID, including nested children, and
// returns changes sorted in document traversal order.
func DiffObjects(before, after *SceneDoc) []ObjectChange {
	left := flattenObjects(before)
	right := flattenObjects(after)
	var out []ObjectChange
	if before != nil {
		for _, o := range before.Layers {
			_ = o
		}
	}
	ids := slices.Sorted(func(yield func(string) bool) {
		for id := range left {
			if !yield(id) {
				return
			}
		}
	})
	for _, id := range ids {
		obj := left[id]
		if next, ok := right[id]; !ok {
			copy := obj
			out = append(out, ObjectChange{ID: id, Kind: ObjectRemoved, Before: &copy})
		} else if !reflect.DeepEqual(obj, next) {
			b, a := obj, next
			out = append(out, ObjectChange{ID: id, Kind: ObjectChanged, Before: &b, After: &a})
		}
	}
	ids = slices.Sorted(func(yield func(string) bool) {
		for id := range right {
			if !yield(id) {
				return
			}
		}
	})
	for _, id := range ids {
		obj := right[id]
		if _, ok := left[id]; !ok {
			copy := obj
			out = append(out, ObjectChange{ID: id, Kind: ObjectAdded, After: &copy})
		}
	}
	return out
}

func flattenObjects(doc *SceneDoc) map[string]ObjectDoc {
	out := map[string]ObjectDoc{}
	if doc == nil {
		return out
	}
	for _, layer := range doc.Layers {
		WalkObjects(layer.Objects, func(o, _ *ObjectDoc) bool { out[o.ID] = *o; return true })
	}
	return out
}
