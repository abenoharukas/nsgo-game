package entities

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
)

type resourceCodec struct {
	name   string
	key    typeKey
	encode func(*World) (json.RawMessage, bool, error)
	decode func(*World, json.RawMessage) error
}

// ResourceSnapshot stores one registered world resource in a deterministic JSON snapshot.
type ResourceSnapshot struct {
	Name string          `json:"name"`
	Data json.RawMessage `json:"data"`
}

// SetResource stores one typed world-level value. Resources survive Clear and are removed by Reset.
func SetResource[T any](w *World, value T) {
	if w == nil || w.disposed {
		return
	}
	if w.resources == nil {
		w.resources = make(map[typeKey]any)
	}
	v := value
	w.resources[typeKeyOf[T]()] = &v
}

// Resource returns the typed world-level value, if present.
func Resource[T any](w *World) (*T, bool) {
	if w == nil || w.disposed || w.resources == nil {
		return nil, false
	}
	v, ok := w.resources[typeKeyOf[T]()].(*T)
	return v, ok
}

// RemoveResource removes the typed world-level value and reports whether it was present.
func RemoveResource[T any](w *World) bool {
	if w == nil || w.disposed || w.resources == nil {
		return false
	}
	k := typeKeyOf[T]()
	if _, ok := w.resources[k]; !ok {
		return false
	}
	delete(w.resources, k)
	return true
}

// RegisterResourceCodec registers a JSON codec for a resource type under a stable snapshot name.
func RegisterResourceCodec[T any](w *World, name string) error {
	if w == nil {
		return errors.New("entities: nil world")
	}
	if name == "" {
		return ErrEmptyCodecName
	}
	k := typeKeyOf[T]()
	if w.resourceCodecs == nil {
		w.resourceCodecs = make(map[string]resourceCodec)
		w.resourceCodecByKey = make(map[typeKey]string)
	}
	if _, ok := w.resourceCodecs[name]; ok {
		return fmt.Errorf("entities: resource codec %q: %w", name, ErrDuplicateCodec)
	}
	if prev, ok := w.resourceCodecByKey[k]; ok {
		return fmt.Errorf("entities: resource type already registered as %q: %w", prev, ErrDuplicateCodec)
	}
	w.resourceCodecs[name] = resourceCodec{name: name, key: k,
		encode: func(w *World) (json.RawMessage, bool, error) {
			v, ok := Resource[T](w)
			if !ok {
				return nil, false, nil
			}
			b, err := json.Marshal(*v)
			return b, true, err
		},
		decode: func(w *World, raw json.RawMessage) error {
			var v T
			if err := json.Unmarshal(raw, &v); err != nil {
				return err
			}
			SetResource(w, v)
			return nil
		},
	}
	w.resourceCodecByKey[k] = name
	w.resourceOrder = append(w.resourceOrder, name)
	slices.Sort(w.resourceOrder)
	return nil
}

// ResourceCodecNames returns registered resource codec names in ascending order.
func (w *World) ResourceCodecNames() []string {
	if w == nil {
		return nil
	}
	return slices.Clone(w.resourceOrder)
}
