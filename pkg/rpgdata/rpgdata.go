// Package rpgdata reads and writes the versioned YAML database an RPG's records live in: classes with level curves and learned skills, actors, skills, enemies and troops, with every ID and cross-reference checked on load. Progression tracks a character's level and experience against a class's linear experience rule.
package rpgdata

import (
	"bytes"
	"fmt"
	"io"
	"slices"

	"github.com/nsgo-dev/game/pkg/loaderr"
	"go.yaml.in/yaml/v3"
)

// CurrentVersion is the schema version Parse reads and Encode writes.
const CurrentVersion = 1

// fixDatabase is the fix a load error gets when no more specific one applies.
const fixDatabase = "write the RPG database as version: 1 YAML with classes, actors, skills, enemies and troops"

// Database is one RPG database file. IDs are unique within each category, and every reference names a record of the category it points at.
type Database struct {
	// Version is the schema version, CurrentVersion.
	Version int `yaml:"version"`
	// Classes are the classes actors belong to.
	Classes []Class `yaml:"classes,omitempty"`
	// Actors are the playable characters.
	Actors []Actor `yaml:"actors,omitempty"`
	// Skills are the skills classes teach.
	Skills []Skill `yaml:"skills,omitempty"`
	// Enemies are the foes troops are made of.
	Enemies []Enemy `yaml:"enemies,omitempty"`
	// Troops are the groups of enemies a battle starts with.
	Troops []Troop `yaml:"troops,omitempty"`
}

// Class is a class: its level cap, experience rule, stat curves and the skills it teaches.
type Class struct {
	// ID identifies the class among the database's classes.
	ID string `yaml:"id"`
	// Name is the display name or its localization key.
	Name string `yaml:"name,omitempty"`
	// MaxLevel is the highest level, or 0 for no cap.
	MaxLevel int `yaml:"maxLevel,omitempty"`
	// LevelXP scales the experience rule: going from level n to n+1 takes n × LevelXP experience. 0 means the class never levels up from experience.
	LevelXP int `yaml:"levelXP,omitempty"`
	// Stats maps a stat name to its value at each level, the first entry being level 1; levels past the end keep the last value.
	Stats map[string][]int `yaml:"stats,omitempty"`
	// Skills are the skills the class learns and the level each is learned at.
	Skills []LearnedSkill `yaml:"skills,omitempty"`
}

// LearnedSkill is a skill a class learns on reaching a level.
type LearnedSkill struct {
	// ID names a skill of the database.
	ID string `yaml:"id"`
	// Level is the level the skill is learned at, 1 or more.
	Level int `yaml:"level"`
}

// Actor is a playable character.
type Actor struct {
	// ID identifies the actor among the database's actors.
	ID string `yaml:"id"`
	// Name is the display name or its localization key.
	Name string `yaml:"name"`
	// Class names the actor's class.
	Class string `yaml:"class"`
	// Level is the initial level, 1 when 0, and at most the class's MaxLevel when it has one.
	Level int `yaml:"level,omitempty"`
}

// Skill is a skill's record. Scope and Formula are free-form text for the game's battle rules to interpret.
type Skill struct {
	// ID identifies the skill among the database's skills.
	ID string `yaml:"id"`
	// Name is the display name or its localization key.
	Name string `yaml:"name"`
	// Scope is who the skill targets, such as self, one_enemy or all_allies.
	Scope string `yaml:"scope"`
	// Formula is the damage or healing formula, such as a.attack * 2 - b.defense.
	Formula string `yaml:"formula,omitempty"`
	// Cost is what using the skill costs, 0 or more.
	Cost int `yaml:"cost,omitempty"`
}

// Enemy is a foe's record.
type Enemy struct {
	ID         string `yaml:"id"`
	Name       string `yaml:"name"`
	HP         int    `yaml:"hp"`
	Attack     int    `yaml:"attack,omitempty"`
	Defense    int    `yaml:"defense,omitempty"`
	Experience int    `yaml:"experience,omitempty"`
	Gold       int    `yaml:"gold,omitempty"`
}

// Troop is a group of enemies a battle starts with.
type Troop struct {
	// ID identifies the troop among the database's troops.
	ID string `yaml:"id"`
	// Members are the troop's enemies and where they stand; a troop has at least one.
	Members []TroopMember `yaml:"members"`
}

// TroopMember is one enemy in a troop and its position.
type TroopMember struct {
	// Enemy names an enemy of the database.
	Enemy string `yaml:"enemy"`
	// X is the member's horizontal position.
	X int `yaml:"x"`
	// Y is the member's vertical position.
	Y int `yaml:"y"`
}

// Parse decodes and validates one database document. It refuses unknown fields, a version other than CurrentVersion, a trailing document and any record Validate refuses, returning a *loaderr.Error with the field and line of the problem.
func Parse(data []byte) (*Database, error) {
	d, err := parse(data)
	if err != nil {
		return nil, loaderr.Locate(err, "", data, fixDatabase)
	}
	return d, nil
}

func parse(data []byte) (*Database, error) {
	if len(bytes.TrimSpace(data)) == 0 {
		return nil, loaderr.Errorf("", fixDatabase, "rpgdata: empty database file")
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var d Database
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

// Encode validates d and writes it as YAML with 2-space indentation: fields in declaration order, lists in their given order and stat names sorted, so Parse then Encode reproduces an encoded file byte for byte.
func Encode(d *Database) ([]byte, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	var b bytes.Buffer
	enc := yaml.NewEncoder(&b)
	enc.SetIndent(2)
	if err := enc.Encode(d); err != nil {
		return nil, fmt.Errorf("rpgdata: encode: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("rpgdata: encode: %w", err)
	}
	return b.Bytes(), nil
}

// Validate checks the version, that IDs are non-empty and unique within each category, that numbers are in range and that every class skill, actor class and troop member names a record that exists. Its errors are *loaderr.Error values naming the field at fault.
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

// StatAt returns the class's value of the named stat at level: the curve's entry for that level, its first entry below level 1, its last entry past its end, and 0 for a stat the class has no curve for.
func (c Class) StatAt(name string, level int) int {
	values := c.Stats[name]
	if len(values) == 0 {
		return 0
	}
	level = max(level, 1)
	level = min(level, len(values))
	return values[level-1]
}

// SkillsLearnedAt returns the IDs of the skills the class learns on reaching level, in the order the class lists them.
func (c Class) SkillsLearnedAt(level int) []string {
	var out []string
	for _, s := range c.Skills {
		if s.Level == level {
			out = append(out, s.ID)
		}
	}
	return out
}

// SortedIDs returns the IDs of the database's classes, sorted and with duplicates removed.
func (d Database) SortedIDs() []string {
	out := make([]string, 0, len(d.Classes))
	for _, c := range d.Classes {
		out = append(out, c.ID)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// Progression is a character's level and the experience gathered toward the next one. Going from level n to n+1 takes n × LevelXP experience; at MaxLevel, when it is above 0, experience no longer levels up.
type Progression struct {
	// Level is the current level, 1 or more.
	Level int `yaml:"level"`
	// Experience is the experience gathered since reaching Level.
	Experience int `yaml:"experience"`
	// MaxLevel is the level cap, or 0 for none.
	MaxLevel int `yaml:"maxLevel"`
	// LevelXP scales the experience each level takes; 0 or less never levels up.
	LevelXP int `yaml:"levelXP"`
}

// NewProgression returns a progression at level, raised to 1 and lowered to maxLevel when it has one, with no experience gathered.
func NewProgression(level, maxLevel, levelXP int) Progression {
	level = max(level, 1)
	if maxLevel > 0 {
		level = min(level, maxLevel)
	}
	return Progression{Level: level, MaxLevel: maxLevel, LevelXP: levelXP}
}

// NeedForNext returns the experience the next level takes in total, or 0 when the progression cannot level up any more.
func (p Progression) NeedForNext() int {
	if p.LevelXP <= 0 || p.MaxLevel > 0 && p.Level >= p.MaxLevel {
		return 0
	}
	return p.Level * p.LevelXP
}

// AddExperience adds xp, levels up as many times as it pays for and returns each level reached, in order. Experience left over after the last level up stays toward the next one; at the level cap it keeps accumulating without effect. A nil progression or an xp of 0 or less changes nothing.
func (p *Progression) AddExperience(xp int) []int {
	if p == nil || xp <= 0 {
		return nil
	}
	p.Experience += xp
	var levels []int
	for need := p.NeedForNext(); need > 0 && p.Experience >= need; need = p.NeedForNext() {
		p.Experience -= need
		p.Level++
		levels = append(levels, p.Level)
	}
	return levels
}
