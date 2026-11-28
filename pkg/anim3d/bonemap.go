package anim3d

import (
	"bytes"
	"fmt"
	"github.com/nsgo-dev/game/internal/yamlzero"
	"go.yaml.in/yaml/v3"
	"sort"
	"strings"
)

// HumanoidBones names the standard humanoid profile.
var HumanoidBones = []string{"Hips", "Spine", "Chest", "Neck", "Head", "LeftUpperArm", "LeftLowerArm", "LeftHand", "RightUpperArm", "RightLowerArm", "RightHand", "LeftUpperLeg", "LeftLowerLeg", "LeftFoot", "RightUpperLeg", "RightLowerLeg", "RightFoot"}

type BoneMap struct {
	Type    string            `yaml:"type"`
	Version int               `yaml:"version"`
	Profile string            `yaml:"profile"`
	Bones   map[string]string `yaml:"bones"`
}

func (m BoneMap) Validate() error {
	if m.Type != "boneMap" || m.Version != 1 {
		return fmt.Errorf("anim3d: bone map requires type boneMap and version 1")
	}
	for k, v := range m.Bones {
		if strings.TrimSpace(k) == "" || strings.TrimSpace(v) == "" {
			return fmt.Errorf("anim3d: bone map contains an empty name")
		}
	}
	return nil
}
func EncodeBoneMap(m BoneMap) ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	if err := e.Encode(yamlzero.Clean(m)); err != nil {
		return nil, err
	}
	return b.Bytes(), e.Close()
}
func DecodeBoneMap(data []byte) (BoneMap, error) {
	var m BoneMap
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&m); err != nil {
		return m, err
	}
	return m, m.Validate()
}

// GuessBoneMap proposes a humanoid map from common suffixes and reports missing targets.
func GuessBoneMap(names []string) (BoneMap, []string) {
	m := BoneMap{Type: "boneMap", Version: 1, Profile: "humanoid", Bones: map[string]string{}}
	for _, role := range HumanoidBones {
		for _, n := range names {
			norm := strings.ToLower(strings.NewReplacer(":", "", "_", "", "-", "", " ", "").Replace(n))
			want := strings.ToLower(role)
			if strings.Contains(norm, want) || strings.Contains(norm, strings.ToLower(strings.TrimPrefix(role, "Left"))) && strings.Contains(strings.ToLower(role), "left") {
				m.Bones[role] = n
				break
			}
		}
	}
	var missing []string
	for _, r := range HumanoidBones {
		if m.Bones[r] == "" {
			missing = append(missing, r)
		}
	}
	sort.Strings(missing)
	return m, missing
}
