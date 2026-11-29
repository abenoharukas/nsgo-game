// Package rpgdata defines versioned YAML records shared by RPG templates.
package rpgdata

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"

	"github.com/nsgo-dev/game/pkg/loaderr"
	"go.yaml.in/yaml/v3"
)

const CurrentVersion = 1

type Database struct {
	Version int     `yaml:"version"`
	Classes []Class `yaml:"classes,omitempty"`
	Actors  []Actor `yaml:"actors,omitempty"`
	Skills  []Skill `yaml:"skills,omitempty"`
	Enemies []Enemy `yaml:"enemies,omitempty"`
	Troops  []Troop `yaml:"troops,omitempty"`
}
type Class struct {
	ID       string           `yaml:"id"`
	Name     string           `yaml:"name,omitempty"`
	MaxLevel int              `yaml:"maxLevel,omitempty"`
	LevelXP  int              `yaml:"levelXP,omitempty"`
	Stats    map[string][]int `yaml:"stats,omitempty"`
	Skills   []LearnedSkill   `yaml:"skills,omitempty"`
}
type LearnedSkill struct {
	ID    string `yaml:"id"`
	Level int    `yaml:"level"`
}
type Actor struct {
	ID    string `yaml:"id"`
	Name  string `yaml:"name"`
	Class string `yaml:"class"`
	Level int    `yaml:"level,omitempty"`
}
type Skill struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Scope   string `yaml:"scope"`
	Formula string `yaml:"formula,omitempty"`
	Cost    int    `yaml:"cost,omitempty"`
}
type Enemy struct {
	ID         string `yaml:"id"`
	Name       string `yaml:"name"`
	HP         int    `yaml:"hp"`
	Attack     int    `yaml:"attack,omitempty"`
	Defense    int    `yaml:"defense,omitempty"`
	Experience int    `yaml:"experience,omitempty"`
	Gold       int    `yaml:"gold,omitempty"`
}
type Troop struct {
	ID      string        `yaml:"id"`
	Members []TroopMember `yaml:"members"`
}
type TroopMember struct {
	Enemy string `yaml:"enemy"`
	X     int    `yaml:"x"`
	Y     int    `yaml:"y"`
}

func Parse(data []byte) (*Database, error) {
	var d Database
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return nil, loaderr.Locate(err, "", data, "remove or rename the fields the format does not define")
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, loaderr.Locate(loaderr.Errorf("", "remove the second document", "rpgdata: trailing YAML document"), "", data, "")
	} else if err != io.EOF {
		return nil, loaderr.Locate(err, "", data, "write one version: 1 document per file")
	}
	if err := d.Validate(); err != nil {
		return nil, loaderr.Locate(err, "", data, "")
	}
	return &d, nil
}
func Encode(d *Database) ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	e := yaml.NewEncoder(&b)
	e.SetIndent(2)
	if err := e.Encode(d); err != nil {
		return nil, err
	}
	e.Close()
	return b.Bytes(), nil
}
func (d *Database) Validate() error {
	if d == nil {
		return loaderr.Errorf("", "start the document with version: 1", "rpgdata: no document")
	}
	if d.Version != CurrentVersion {
		return loaderr.Errorf("version", fmt.Sprintf("set version to %d", CurrentVersion), "rpgdata: unsupported version %d (want %d)", d.Version, CurrentVersion)
	}
	ids := map[string]bool{}
	for i, c := range d.Classes {
		if err := validID(c.ID, ids); err != nil {
			return loaderr.Errorf(loaderr.Join("classes", i, "id"), fmt.Sprintf("give the class a unique id such as %q", "hero"), "class: %w", err)
		}
		if c.MaxLevel < 0 {
			return loaderr.Errorf(loaderr.Join("classes", i, "maxLevel"), "set maxLevel to a non-negative number", "class %q has invalid maxLevel", c.ID)
		}
		if c.LevelXP < 0 {
			return loaderr.Errorf(loaderr.Join("classes", i, "levelXP"), "set levelXP to a non-negative number", "class %q has invalid levelXP", c.ID)
		}
		names := make([]string, 0, len(c.Stats))
		for name := range c.Stats {
			names = append(names, name)
		}
		slices.Sort(names)
		for _, name := range names {
			if len(c.Stats[name]) == 0 {
				return loaderr.Errorf(loaderr.Join("classes", i, "stats", name), fmt.Sprintf("give the %s curve at least one value", name), "class %q has an empty %s curve", c.ID, name)
			}
		}
		for j, s := range c.Skills {
			if s.Level < 1 {
				return loaderr.Errorf(loaderr.Join("classes", i, "skills", j, "level"), "learn the skill at level 1 or later", "class %q skill %q has invalid level", c.ID, s.ID)
			}
			if c.MaxLevel > 0 && s.Level > c.MaxLevel {
				return loaderr.Errorf(loaderr.Join("classes", i, "skills", j, "level"), fmt.Sprintf("learn it at level %d or lower", c.MaxLevel), "class %q skill %q is learned past its level cap", c.ID, s.ID)
			}
			if !d.skillDefined(s.ID) {
				return loaderr.Errorf(loaderr.Join("classes", i, "skills", j, "id"), "learn a skill the skills list defines", "class %q learns unknown skill %q", c.ID, s.ID)
			}
		}
	}
	classes := map[string]bool{}
	for _, c := range d.Classes {
		classes[c.ID] = true
	}
	for i, a := range d.Actors {
		if err := validID(a.ID, ids); err != nil {
			return loaderr.Errorf(loaderr.Join("actors", i, "id"), "give the actor a unique id", "actor: %w", err)
		}
		if !classes[a.Class] {
			return loaderr.Errorf(loaderr.Join("actors", i, "class"), "name a class the database defines", "actor %q references unknown class %q", a.ID, a.Class)
		}
	}
	for i, s := range d.Skills {
		if err := validID(s.ID, ids); err != nil {
			return loaderr.Errorf(loaderr.Join("skills", i, "id"), "give the skill a unique id", "skill: %w", err)
		}
		if s.Scope == "" {
			return loaderr.Errorf(loaderr.Join("skills", i, "scope"), "set scope to one of self, one_enemy, all_enemies, one_ally, all_allies or random_enemies", "skill %q has no scope", s.ID)
		}
	}
	enemies := map[string]bool{}
	for i, e := range d.Enemies {
		if err := validID(e.ID, ids); err != nil {
			return loaderr.Errorf(loaderr.Join("enemies", i, "id"), "give the enemy a unique id", "enemy: %w", err)
		}
		if e.HP < 1 {
			return loaderr.Errorf(loaderr.Join("enemies", i, "hp"), "set hp to at least 1", "enemy %q has non-positive hp", e.ID)
		}
		if e.Attack < 0 {
			return loaderr.Errorf(loaderr.Join("enemies", i, "attack"), "set attack to a non-negative number", "enemy %q has a negative attack", e.ID)
		}
		if e.Defense < 0 {
			return loaderr.Errorf(loaderr.Join("enemies", i, "defense"), "set defense to a non-negative number", "enemy %q has a negative defense", e.ID)
		}
		enemies[e.ID] = true
	}
	for i, t := range d.Troops {
		if err := validID(t.ID, ids); err != nil {
			return loaderr.Errorf(loaderr.Join("troops", i, "id"), "give the troop a unique id", "troop: %w", err)
		}
		if len(t.Members) == 0 {
			return loaderr.Errorf(loaderr.Join("troops", i, "members"), "give the troop at least one member", "troop %q has no members", t.ID)
		}
		for j, m := range t.Members {
			if !enemies[m.Enemy] {
				return loaderr.Errorf(loaderr.Join("troops", i, "members", j, "enemy"), "place an enemy the database defines", "troop %q references unknown enemy %q", t.ID, m.Enemy)
			}
		}
	}
	return nil
}

// Class returns the class with the id, or nil when the database has none.
func (d *Database) Class(id string) *Class {
	if d == nil {
		return nil
	}
	for i := range d.Classes {
		if d.Classes[i].ID == id {
			return &d.Classes[i]
		}
	}
	return nil
}

// Enemy returns the enemy with the id, or nil when the database has none.
func (d *Database) Enemy(id string) *Enemy {
	if d == nil {
		return nil
	}
	for i := range d.Enemies {
		if d.Enemies[i].ID == id {
			return &d.Enemies[i]
		}
	}
	return nil
}

// skillDefined reports whether the skills list defines the learned skill id.
func (d *Database) skillDefined(id string) bool {
	for _, s := range d.Skills {
		if s.ID == id {
			return true
		}
	}
	return false
}

func validID(id string, seen map[string]bool) error {
	if id == "" || seen[id] {
		return fmt.Errorf("duplicate or empty id %q", id)
	}
	seen[id] = true
	return nil
}

type Progression struct {
	Level      int `yaml:"level"`
	Experience int `yaml:"experience"`
	MaxLevel   int `yaml:"maxLevel"`
	LevelXP    int `yaml:"levelXP"`
}

func NewProgression(level, maxLevel, levelXP int) Progression {
	if level < 1 {
		level = 1
	}
	return Progression{Level: level, MaxLevel: maxLevel, LevelXP: levelXP}
}
func (p Progression) NeedForNext() int {
	if p.LevelXP <= 0 || p.Level >= p.MaxLevel && p.MaxLevel > 0 {
		return 0
	}
	return p.Level * p.LevelXP
}
func (p *Progression) AddExperience(xp int) []int {
	if p == nil || xp <= 0 {
		return nil
	}
	p.Experience += xp
	var levels []int
	for p.NeedForNext() > 0 && p.Experience >= p.NeedForNext() {
		p.Experience -= p.NeedForNext()
		p.Level++
		levels = append(levels, p.Level)
	}
	return levels
}
func (c Class) StatAt(name string, level int) int {
	values := c.Stats[name]
	if len(values) == 0 {
		return 0
	}
	if level < 1 {
		level = 1
	}
	if level > len(values) {
		level = len(values)
	}
	return values[level-1]
}
func (d Database) SortedIDs() []string {
	out := make([]string, 0)
	for _, c := range d.Classes {
		out = append(out, c.ID)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

var _ = math.MaxInt
