package editor

import (
	"crypto/sha256"
	"encoding/hex"

	"go.yaml.in/yaml/v3"
)

// ObjectVersion returns a stable content hash of the resolved object's canonical
// YAML. It changes when that object changes and is independent of selection,
// viewport and unrelated objects.
func (e *Editor) ObjectVersion(id string) string {
	obj, _ := e.FindResolvedObject(id)
	if obj == nil {
		return ""
	}
	data, err := yaml.Marshal(obj)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
