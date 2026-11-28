package sceneformat

import "reflect"

// ObjectChange records a scene object addition, removal or replacement.
type ObjectChange struct {
	ID     string
	Before *ObjectDoc
	After  *ObjectDoc
}
type SceneDiff struct{ Added, Removed, Changed []ObjectChange }

// DiffScenes computes deterministic top-level object changes by ID.
func DiffScenes(oldDoc, newDoc *SceneDoc) SceneDiff {
	old := map[string]ObjectDoc{}
	newm := map[string]ObjectDoc{}
	if oldDoc != nil {
		for _, l := range oldDoc.Layers {
			for _, o := range l.Objects {
				old[o.ID] = o
			}
		}
	}
	if newDoc != nil {
		for _, l := range newDoc.Layers {
			for _, o := range l.Objects {
				newm[o.ID] = o
			}
		}
	}
	d := SceneDiff{}
	for id, o := range newm {
		if b, ok := old[id]; !ok {
			c := o
			d.Added = append(d.Added, ObjectChange{ID: id, After: &c})
		} else if !reflect.DeepEqual(b, o) {
			bb, aa := b, o
			d.Changed = append(d.Changed, ObjectChange{ID: id, Before: &bb, After: &aa})
		}
	}
	for id, o := range old {
		if _, ok := newm[id]; !ok {
			c := o
			d.Removed = append(d.Removed, ObjectChange{ID: id, Before: &c})
		}
	}
	return d
}
