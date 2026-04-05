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

// ── DefaultNameDB ─────────────────────────────────────────────────────────────

func TestDefaultNameDB_ContainsExpectedTypes(t *testing.T) {
	db := DefaultNameDB()
	for _, nameType := range []string{TypeFantasy, TypeCyberpunk} {
		lists, ok := db[nameType]
		if !ok {
			t.Errorf("DefaultNameDB() missing type %q", nameType)
			continue
		}
		if len(lists.First) == 0 {
			t.Errorf("DefaultNameDB()[%q].First is empty", nameType)
		}
		if len(lists.Last) == 0 {
			t.Errorf("DefaultNameDB()[%q].Last is empty", nameType)
		}
	}
}

// ── DefaultNameLists ──────────────────────────────────────────────────────────

func TestDefaultNameLists_Fantasy(t *testing.T) {
	lists := DefaultNameLists(TypeFantasy)
	if len(lists.First) == 0 || len(lists.Last) == 0 {
		t.Error("DefaultNameLists(fantasy) returned empty lists")
	}
}

func TestDefaultNameLists_Cyberpunk(t *testing.T) {
	lists := DefaultNameLists(TypeCyberpunk)
	if len(lists.First) == 0 || len(lists.Last) == 0 {
		t.Error("DefaultNameLists(cyberpunk) returned empty lists")
	}
}

func TestDefaultNameLists_EmptyTypeDefaultsToFantasy(t *testing.T) {
	explicit := DefaultNameLists(TypeFantasy)
	implicit := DefaultNameLists("")
	if len(explicit.First) != len(implicit.First) {
		t.Error("DefaultNameLists(\"\") should equal DefaultNameLists(TypeFantasy)")
	}
}

func TestDefaultNameLists_UnknownTypeFallsBackToFantasy(t *testing.T) {
	lists := DefaultNameLists("unknown")
	fantasy := DefaultNameLists(TypeFantasy)
	if len(lists.First) != len(fantasy.First) {
		t.Errorf("unknown type should fall back to fantasy, got %d names", len(lists.First))
	}
}

// ── LoadNameDB ────────────────────────────────────────────────────────────────

func TestLoadNameDB_ValidYAML(t *testing.T) {
	data := "fantasy:\n  first:\n    - Alice\n    - Bob\n  last:\n    - Smith\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	db, err := LoadNameDB(readFn, "names.yml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lists, ok := db[TypeFantasy]
	if !ok {
		t.Fatal("fantasy type missing from loaded DB")
	}
	if len(lists.First) != 2 || lists.First[0] != "Alice" {
		t.Errorf("unexpected First list: %v", lists.First)
	}
}

func TestLoadNameDB_StripsWhitespace(t *testing.T) {
	data := "fantasy:\n  first:\n    - \"  Alice  \"\n    - \"  \"\n  last:\n    - Smith\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	db, err := LoadNameDB(readFn, "names.yml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lists := db[TypeFantasy]
	if len(lists.First) != 1 || lists.First[0] != "Alice" {
		t.Errorf("expected [Alice], got %v", lists.First)
	}
}

func TestLoadNameDB_ReadError_FallsBackToDefault(t *testing.T) {
	readFn := func(string) ([]byte, error) { return nil, fmt.Errorf("not found") }

	db, _ := LoadNameDB(readFn, "names.yml")
	def := DefaultNameDB()
	if len(db[TypeFantasy].First) != len(def[TypeFantasy].First) {
		t.Errorf("expected default names on read error")
	}
}

func TestLoadNameDB_EmptyFirstList_TypeDropped(t *testing.T) {
	data := "fantasy:\n  first:\n  last:\n    - Smith\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	db, _ := LoadNameDB(readFn, "names.yml")
	if _, ok := db[TypeFantasy]; ok {
		t.Error("type with empty first list should be dropped")
	}
}

func TestLoadNameDB_MultipleTypes(t *testing.T) {
	data := "fantasy:\n  first:\n    - Aria\n  last:\n    - Storm\ncyberpunk:\n  first:\n    - Hex\n  last:\n    - Chen\n"
	readFn := func(string) ([]byte, error) { return []byte(data), nil }

	db, err := LoadNameDB(readFn, "names.yml")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := db[TypeFantasy]; !ok {
		t.Error("fantasy type missing")
	}
	if _, ok := db[TypeCyberpunk]; !ok {
		t.Error("cyberpunk type missing")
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
	lists := DefaultNameLists(TypeFantasy)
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
	lists := DefaultNameLists(TypeFantasy)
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
