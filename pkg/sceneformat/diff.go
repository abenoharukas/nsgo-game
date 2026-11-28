package sceneformat

import "reflect"

type ObjectChange struct {
	ID            string
	Before, After *ObjectDoc
}
type SceneDiff struct{ Added, Removed, Changed []ObjectChange }

func DiffScenes(oldDoc, newDoc *SceneDoc) SceneDiff {
	old := map[string]*ObjectDoc{}
	newm := map[string]*ObjectDoc{}
	if oldDoc != nil {
		for _, l := range oldDoc.Layers {
			WalkObjects(l.Objects, func(o, _ *ObjectDoc) bool { old[o.ID] = o; return true })
		}
	}
	if newDoc != nil {
		for _, l := range newDoc.Layers {
			WalkObjects(l.Objects, func(o, _ *ObjectDoc) bool { newm[o.ID] = o; return true })
		}
	}
	d := SceneDiff{}
	for id, o := range old {
		n, ok := newm[id]
		if !ok {
			d.Removed = append(d.Removed, ObjectChange{ID: id, Before: o})
		} else if !reflect.DeepEqual(o, n) {
			d.Changed = append(d.Changed, ObjectChange{ID: id, Before: o, After: n})
		}
	}
	for id, n := range newm {
		if _, ok := old[id]; !ok {
			d.Added = append(d.Added, ObjectChange{ID: id, After: n})
		}
	}
	return d
}
