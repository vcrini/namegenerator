package namegenerator

import (
	"fmt"
	"strings"
	"testing"
)

// ── CapitalizeWord ────────────────────────────────────────────────────────────

func TestCapitalizeWord(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"", ""},
		{"hello", "Hello"},
		{"Hello", "Hello"},
		{"WORLD", "WORLD"},
		{"a", "A"},
		{"123abc", "123abc"},
	}
	for _, tc := range tests {
		if got := CapitalizeWord(tc.in); got != tc.want {
			t.Errorf("CapitalizeWord(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// ── DefaultNameLists ──────────────────────────────────────────────────────────

func TestDefaultNameLists_NotEmpty(t *testing.T) {
	lists := DefaultNameLists()
	if len(lists.First) == 0 {
		t.Error("DefaultNameLists().First is empty")
	}
	if len(lists.Last) == 0 {
		t.Error("DefaultNameLists().Last is empty")
	}
}

// ── LoadNameLists ─────────────────────────────────────────────────────────────

func TestLoadNameLists_ValidYAML(t *testing.T) {
	data := "first:\n  - Alice\n  - Bob\nlast:\n  - Smith\n  - Jones\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	lists, err := LoadNameLists(readFn, "names.yml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lists.First) != 2 || lists.First[0] != "Alice" {
		t.Errorf("unexpected First list: %v", lists.First)
	}
	if len(lists.Last) != 2 || lists.Last[1] != "Jones" {
		t.Errorf("unexpected Last list: %v", lists.Last)
	}
}

func TestLoadNameLists_StripsWhitespace(t *testing.T) {
	data := "first:\n  - \"  Alice  \"\n  - \"  \"\nlast:\n  - Smith\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	lists, err := LoadNameLists(readFn, "names.yml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(lists.First) != 1 || lists.First[0] != "Alice" {
		t.Errorf("expected [Alice], got %v", lists.First)
	}
}

func TestLoadNameLists_ReadError_FallsBackToDefault(t *testing.T) {
	readFn := func(string) ([]byte, error) { return nil, fmt.Errorf("not found") }

	lists, _ := LoadNameLists(readFn, "names.yml")
	def := DefaultNameLists()
	if len(lists.First) != len(def.First) {
		t.Errorf("expected default names, got %v", lists.First)
	}
}

func TestLoadNameLists_EmptyFirstList_FallsBackToDefault(t *testing.T) {
	data := "first:\nlast:\n  - Smith\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	lists, _ := LoadNameLists(readFn, "names.yml")
	def := DefaultNameLists()
	if len(lists.First) != len(def.First) {
		t.Errorf("expected default names on empty first list, got %v", lists.First)
	}
}

// ── RandomPNGName ─────────────────────────────────────────────────────────────

func TestRandomPNGName_EmptyFirstReturnsUnknown(t *testing.T) {
	lists := NameLists{}
	if got := RandomPNGName(lists); got != "Unknown" {
		t.Errorf("expected Unknown, got %q", got)
	}
}

func TestRandomPNGName_NoLastReturnsFirstOnly(t *testing.T) {
	lists := NameLists{First: []string{"Aria"}}
	if got := RandomPNGName(lists); got != "Aria" {
		t.Errorf("expected Aria, got %q", got)
	}
}

func TestRandomPNGName_WithBothLists(t *testing.T) {
	lists := NameLists{
		First: []string{"Aria"},
		Last:  []string{"Storm"},
	}
	got := RandomPNGName(lists)
	if got != "Aria Storm" {
		t.Errorf("expected 'Aria Storm', got %q", got)
	}
}

func TestRandomPNGName_ReturnsFromLists(t *testing.T) {
	lists := DefaultNameLists()
	for i := 0; i < 20; i++ {
		name := RandomPNGName(lists)
		parts := strings.SplitN(name, " ", 2)
		if !containsStr(lists.First, parts[0]) {
			t.Errorf("first name %q not in First list", parts[0])
		}
		if len(parts) == 2 && !containsStr(lists.Last, parts[1]) {
			t.Errorf("last name %q not in Last list", parts[1])
		}
	}
}

// ── UniqueRandomPNGName ───────────────────────────────────────────────────────

func TestUniqueRandomPNGName_IsUnique(t *testing.T) {
	lists := NameLists{
		First: []string{"Aria", "Brom", "Cala"},
		Last:  []string{"Stone", "Wind"},
	}
	existing := []string{"Aria Stone", "Aria Wind", "Brom Stone"}
	seen := make(map[string]struct{}, len(existing))
	for _, n := range existing {
		seen[n] = struct{}{}
	}
	for i := 0; i < 30; i++ {
		name := UniqueRandomPNGName(existing, lists)
		if _, ok := seen[name]; ok {
			t.Errorf("UniqueRandomPNGName returned existing name %q", name)
		}
	}
}

func TestUniqueRandomPNGName_NoExisting(t *testing.T) {
	lists := DefaultNameLists()
	name := UniqueRandomPNGName(nil, lists)
	if name == "" || name == "Unknown" {
		t.Errorf("unexpected name: %q", name)
	}
}

func containsStr(slice []string, s string) bool {
	for _, v := range slice {
		if v == s {
			return true
		}
	}
	return false
}
