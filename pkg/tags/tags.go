package tags

import (
	"bytes"
	"fmt"
	"go.yaml.in/yaml/v3"
	"regexp"
	"sort"
	"strings"
)

const Version = 1

var tagRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*(\.[A-Za-z][A-Za-z0-9_-]*)*$`)

type Definition struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
}
type Registry struct {
	Version int          `yaml:"version"`
	Tags    []Definition `yaml:"tags"`
}

func Parse(data []byte) (*Registry, error) {
	var r Registry
	d := yaml.NewDecoder(bytes.NewReader(data))
	d.KnownFields(true)
	if err := d.Decode(&r); err != nil {
		return nil, err
	}
	if r.Version != Version {
		return nil, fmt.Errorf("tags: unsupported version %d", r.Version)
	}
	seen := map[string]bool{}
	for _, t := range r.Tags {
		if !tagRE.MatchString(t.Name) || seen[t.Name] {
			return nil, fmt.Errorf("tags: invalid or duplicate %q", t.Name)
		}
		seen[t.Name] = true
	}
	return &r, nil
}
func Encode(r *Registry) ([]byte, error) {
	if r == nil || r.Version != Version {
		return nil, fmt.Errorf("tags: version must be %d", Version)
	}
	cp := *r
	cp.Tags = append([]Definition(nil), r.Tags...)
	sort.Slice(cp.Tags, func(i, j int) bool { return cp.Tags[i].Name < cp.Tags[j].Name })
	return yaml.Marshal(cp)
}
func (r *Registry) Has(name string) bool {
	if r == nil {
		return false
	}
	for _, t := range r.Tags {
		if t.Name == name {
			return true
		}
	}
	return false
}

type Container map[string]int

func (c Container) Add(name string) {
	if tagRE.MatchString(name) {
		c[name]++
	}
}
func (c Container) Remove(name string) {
	if c[name] > 1 {
		c[name]--
	} else {
		delete(c, name)
	}
}
func (c Container) HasExact(name string) bool { return c[name] > 0 }
func (c Container) Has(name string) bool {
	for t, n := range c {
		if n > 0 && (t == name || strings.HasPrefix(name, t+".") || strings.HasPrefix(t, name+".")) {
			return true
		}
	}
	return false
}

type Query struct {
	All  []string `yaml:"all,omitempty"`
	Any  []string `yaml:"any,omitempty"`
	None []string `yaml:"none,omitempty"`
}

func (q Query) Match(c Container) bool {
	for _, t := range q.All {
		if !c.Has(t) {
			return false
		}
	}
	if len(q.Any) > 0 {
		ok := false
		for _, t := range q.Any {
			if c.Has(t) {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	for _, t := range q.None {
		if c.Has(t) {
			return false
		}
	}
	return true
}
