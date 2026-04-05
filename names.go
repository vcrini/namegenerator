package namegenerator

import (
	_ "embed"
	"math/rand/v2"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed config/names.yml
var embeddedNames []byte

const (
	TypeFantasy   = "fantasy"
	TypeCyberpunk = "cyberpunk"
)

// NameLists holds first and last name lists used for random NPC name generation.
type NameLists struct {
	First []string `yaml:"first"`
	Last  []string `yaml:"last"`
}

// NameDB holds name lists indexed by type (e.g. "fantasy", "cyberpunk").
type NameDB map[string]NameLists

// CapitalizeWord returns s with its first letter upper-cased.
func CapitalizeWord(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// DefaultNameDB parses and returns the embedded names.yml as a NameDB.
// On parse failure it returns a minimal built-in fallback.
func DefaultNameDB() NameDB {
	var db NameDB
	if err := yaml.Unmarshal(embeddedNames, &db); err != nil {
		return NameDB{
			TypeFantasy: NameLists{
				First: []string{"Alucard", "Dahlia", "Emrys", "Harlow", "Nyx"},
				Last:  []string{"Abbot", "Hartley", "Novak", "Thorn", "York"},
			},
		}
	}
	return db
}

// DefaultNameLists returns the name lists for the given type from the embedded
// names.yml. If nameType is empty, TypeFantasy is used. Falls back to fantasy
// if the requested type is not found.
func DefaultNameLists(nameType string) NameLists {
	if nameType == "" {
		nameType = TypeFantasy
	}
	db := DefaultNameDB()
	if lists, ok := db[nameType]; ok {
		return lists
	}
	if lists, ok := db[TypeFantasy]; ok {
		return lists
	}
	return NameLists{}
}

// LoadNameDB loads a NameDB from a YAML file using readFn.
// On error it falls back to DefaultNameDB.
func LoadNameDB(readFn func(string) ([]byte, error), path string) (NameDB, error) {
	data, err := readFn(path)
	if err != nil {
		return DefaultNameDB(), err
	}
	var db NameDB
	if err := yaml.Unmarshal(data, &db); err != nil {
		return DefaultNameDB(), err
	}
	cleaned := make(NameDB, len(db))
	for nameType, lists := range db {
		var cl NameLists
		for _, name := range lists.First {
			if name = strings.TrimSpace(name); name != "" {
				cl.First = append(cl.First, name)
			}
		}
		for _, name := range lists.Last {
			if name = strings.TrimSpace(name); name != "" {
				cl.Last = append(cl.Last, name)
			}
		}
		if len(cl.First) > 0 {
			cleaned[nameType] = cl
		}
	}
	return cleaned, nil
}

// RandomPNGName returns a random name composed of a first (and optionally
// last) name drawn from lists.
func RandomPNGName(lists NameLists) string {
	if len(lists.First) == 0 {
		return "Unknown"
	}
	if len(lists.Last) == 0 {
		return lists.First[rand.IntN(len(lists.First))]
	}
	return lists.First[rand.IntN(len(lists.First))] + " " + lists.Last[rand.IntN(len(lists.Last))]
}

// UniqueRandomPNGName generates a random name that is not already present in
// existing. The existing slice elements must expose their name via a plain
// string; callers pass the existing names pre-extracted.
func UniqueRandomPNGName(existing []string, lists NameLists) string {
	seen := make(map[string]struct{}, len(existing))
	for _, n := range existing {
		seen[n] = struct{}{}
	}
	for {
		name := RandomPNGName(lists)
		if _, ok := seen[name]; !ok {
			return name
		}
	}
}
