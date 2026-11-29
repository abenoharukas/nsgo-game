// Package rpgdata defines versioned YAML records shared by RPG templates.
package rpgdata

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"sort"

	"go.yaml.in/yaml/v3"
)

const CurrentVersion = 1

// Database is one RPG database file. IDs are unique across the database, and every actor class and troop member names a record that exists.
type Database struct {
	Version int     `yaml:"version"`
	Classes []Class `yaml:"classes,omitempty"`
	Actors  []Actor `yaml:"actors,omitempty"`
	Skills  []Skill `yaml:"skills,omitempty"`
	Enemies []Enemy `yaml:"enemies,omitempty"`
	Troops  []Troop `yaml:"troops,omitempty"`
}

// Class is a class: its level cap, experience rule, stat curves and the skills it teaches.
type Class struct {
	ID       string           `yaml:"id"`
	Name     string           `yaml:"name,omitempty"`
	MaxLevel int              `yaml:"maxLevel,omitempty"`
	LevelXP  int              `yaml:"levelXP,omitempty"`
	Stats    map[string][]int `yaml:"stats,omitempty"`
	Skills   []LearnedSkill   `yaml:"skills,omitempty"`
}

// LearnedSkill is a skill a class learns on reaching a level.
type LearnedSkill struct {
	ID    string `yaml:"id"`
	Level int    `yaml:"level"`
}

// Actor is a playable character.
type Actor struct {
	ID    string `yaml:"id"`
	Name  string `yaml:"name"`
	Class string `yaml:"class"`
	Level int    `yaml:"level,omitempty"`
}

// Skill is a skill's record. Scope and Formula are free-form text for the game's battle rules to interpret.
type Skill struct {
	ID      string `yaml:"id"`
	Name    string `yaml:"name"`
	Scope   string `yaml:"scope"`
	Formula string `yaml:"formula,omitempty"`
	Cost    int    `yaml:"cost,omitempty"`
}

// Enemy is a foe's record.
type Enemy struct {
	ID         string `yaml:"id"`
	Name       string `yaml:"name"`
	HP         int    `yaml:"hp"`
	Experience int    `yaml:"experience,omitempty"`
	Gold       int    `yaml:"gold,omitempty"`
}

// Troop is a group of enemies a battle starts with.
type Troop struct {
	ID      string        `yaml:"id"`
	Members []TroopMember `yaml:"members"`
}

// TroopMember is one enemy in a troop and its position.
type TroopMember struct {
	Enemy string `yaml:"enemy"`
	X     int    `yaml:"x"`
	Y     int    `yaml:"y"`
}

// Parse decodes and validates one database document. It refuses unknown fields, a trailing document and any database Validate refuses.
func Parse(data []byte) (*Database, error) {
	var d Database
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return nil, err
	}
	var extra any
	if err := dec.Decode(&extra); err == nil {
		return nil, errors.New("rpgdata: trailing YAML document")
	} else if err != io.EOF {
		return nil, fmt.Errorf("rpgdata: decode trailing YAML: %w", err)
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	return &d, nil
}

// Encode validates d and writes it as YAML with 2-space indentation.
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

// Validate checks the version, that IDs are non-empty and unique, that levels, experience rules and enemy HP are in range, that skills have a scope, and that every actor class and troop member names a record that exists.
func (d *Database) Validate() error {
	if d == nil || d.Version != CurrentVersion {
		return errors.New("rpgdata: unsupported version")
	}
	ids := map[string]bool{}
	for _, c := range d.Classes {
		if err := validID(c.ID, ids); err != nil {
			return fmt.Errorf("class: %w", err)
		}
		if c.MaxLevel < 0 || c.LevelXP < 0 {
			return fmt.Errorf("class %q has invalid progression", c.ID)
		}
		for _, s := range c.Skills {
			if s.Level < 1 {
				return fmt.Errorf("class %q skill %q has invalid level", c.ID, s.ID)
			}
		}
	}
	classes := map[string]bool{}
	for _, c := range d.Classes {
		classes[c.ID] = true
	}
	for _, a := range d.Actors {
		if err := validID(a.ID, ids); err != nil {
			return fmt.Errorf("actor: %w", err)
		}
		if !classes[a.Class] {
			return fmt.Errorf("actor %q references unknown class %q", a.ID, a.Class)
		}
	}
	for _, s := range d.Skills {
		if err := validID(s.ID, ids); err != nil {
			return fmt.Errorf("skill: %w", err)
		}
		if s.Scope == "" {
			return fmt.Errorf("skill %q has no scope", s.ID)
		}
	}
	enemies := map[string]bool{}
	for _, e := range d.Enemies {
		if err := validID(e.ID, ids); err != nil {
			return fmt.Errorf("enemy: %w", err)
		}
		if e.HP < 1 {
			return fmt.Errorf("enemy %q has non-positive hp", e.ID)
		}
		enemies[e.ID] = true
	}
	for _, t := range d.Troops {
		if err := validID(t.ID, ids); err != nil {
			return fmt.Errorf("troop: %w", err)
		}
		for _, m := range t.Members {
			if !enemies[m.Enemy] {
				return fmt.Errorf("troop %q references unknown enemy %q", t.ID, m.Enemy)
			}
		}
	}
	return nil
}
func validID(id string, seen map[string]bool) error {
	if id == "" || seen[id] {
		return fmt.Errorf("duplicate or empty id %q", id)
	}
	seen[id] = true
	return nil
}

// Progression is a character's level and the experience gathered toward the next one. Going from level n to n+1 takes n × LevelXP experience; at MaxLevel, when it is above 0, experience no longer levels up.
type Progression struct {
	Level      int `yaml:"level"`
	Experience int `yaml:"experience"`
	MaxLevel   int `yaml:"maxLevel"`
	LevelXP    int `yaml:"levelXP"`
}

// NewProgression returns a progression at level, raised to 1, with no experience gathered.
func NewProgression(level, maxLevel, levelXP int) Progression {
	if level < 1 {
		level = 1
	}
	return Progression{Level: level, MaxLevel: maxLevel, LevelXP: levelXP}
}

// NeedForNext returns the experience the next level takes in total, or 0 when the progression cannot level up any more.
func (p Progression) NeedForNext() int {
	if p.LevelXP <= 0 || p.Level >= p.MaxLevel && p.MaxLevel > 0 {
		return 0
	}
	return p.Level * p.LevelXP
}

// AddExperience adds xp, levels up as many times as it pays for and returns each level reached, in order. Experience left over after the last level up stays toward the next one. A nil progression or an xp of 0 or less changes nothing.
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

// StatAt returns the class's value of the named stat at level: the curve's entry for that level, its first entry below level 1, its last entry past its end, and 0 for a stat the class has no curve for.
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

// SortedIDs returns the IDs of the database's classes, sorted, each once.
func (d Database) SortedIDs() []string {
	out := make([]string, 0)
	for _, c := range d.Classes {
		out = append(out, c.ID)
	}
	sort.Strings(out)
	return slices.Compact(out)
}

var _ = math.MaxInt
