package mapper

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

// TestMapSourcesToStructMergesAliasesWithoutModifyingInputs checks recursive
// alias resolution, list replacement, and preservation of source maps.
func TestMapSourcesToStructMergesAliasesWithoutModifyingInputs(t *testing.T) {
	type database struct {
		Host string `json:"host"`
		Port int    `json:"port"`
	}
	type config struct {
		private  string
		Title    string    `json:"title" env:"APP_TITLE"`
		Database *database `json:"database" env:"DB"`
		Tags     []string  `json:"tags"`
	}

	base := map[string]any{
		"title":    "old",
		"database": map[string]any{"host": "db.local", "port": 1000},
		"tags":     []any{"one", "two"},
	}
	override := map[string]any{
		"APP_TITLE": "new",
		"DB":        map[string]any{"PORT": 2000},
		"tags":      []any{"replacement"},
	}
	originalBase := map[string]any{
		"title":    "old",
		"database": map[string]any{"host": "db.local", "port": 1000},
		"tags":     []any{"one", "two"},
	}
	originalOverride := map[string]any{
		"APP_TITLE": "new",
		"DB":        map[string]any{"PORT": 2000},
		"tags":      []any{"replacement"},
	}
	got := config{private: "preserved"}
	err := (Reflect{Options: Options{Strict: true}}).MapSourcesToStruct([]map[string]any{base, override}, &got)
	if err != nil {
		t.Fatal(err)
	}
	want := config{private: "preserved", Title: "new", Database: &database{Host: "db.local", Port: 2000}, Tags: []string{"replacement"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("mapped config = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(base, originalBase) || !reflect.DeepEqual(override, originalOverride) {
		t.Fatalf("source maps were modified: base=%#v override=%#v", base, override)
	}
}

// TestMapSourcesToStructRejectsAmbiguousNestedKeys checks error context and target preservation.
func TestMapSourcesToStructRejectsAmbiguousNestedKeys(t *testing.T) {
	type config struct {
		Database struct {
			Host string `json:"host" env:"DB_HOST"`
		} `json:"database"`
	}
	got := config{}
	got.Database.Host = "unchanged"
	err := (Reflect{}).MapSourcesToStruct([]map[string]any{
		{"database": map[string]any{"host": "first"}},
		{"database": map[string]any{"host": "second", "DB_HOST": "ambiguous"}},
	}, &got)
	if !errors.Is(err, zenitherrors.ErrInvalidValue) || !strings.Contains(err.Error(), "source 2") {
		t.Fatalf("error = %v, want source 2 invalid value", err)
	}
	var configErr *zenitherrors.ConfigError
	if !errors.As(err, &configErr) || configErr.FieldPath() != "database.host" {
		t.Fatalf("error = %v, want database.host field path", err)
	}
	if got.Database.Host != "unchanged" {
		t.Fatalf("target changed on merge error: %#v", got)
	}
}

// TestMapSourcesToStructRejectsUnknownAndInvalidTargets checks strict mapping and target validation.
func TestMapSourcesToStructRejectsUnknownAndInvalidTargets(t *testing.T) {
	type config struct {
		private string
		Name    string `json:"name"`
	}

	t.Run("unexported field is unknown", func(t *testing.T) {
		got := config{private: "preserved"}
		err := (Reflect{Options: Options{Strict: true}}).MapSourcesToStruct([]map[string]any{{"private": "changed"}}, &got)
		if !errors.Is(err, zenitherrors.ErrUnknownField) {
			t.Fatalf("error = %v, want unknown field", err)
		}
		if got.private != "preserved" {
			t.Fatalf("unexported field changed: %q", got.private)
		}
	})
	t.Run("nil target", func(t *testing.T) {
		err := (Reflect{}).MapSourcesToStruct([]map[string]any{{"name": "value"}}, nil)
		if !errors.Is(err, zenitherrors.ErrInvalidTarget) {
			t.Fatalf("error = %v, want invalid target", err)
		}
	})
}

// TestRegressionMapSourcesToStructSkipsUnexportedAliases checks that private fields do not shadow exported aliases.
func TestRegressionMapSourcesToStructSkipsUnexportedAliases(t *testing.T) {
	type config struct {
		private string
		Name    string `json:"private"`
	}
	got := config{private: "preserved"}
	err := (Reflect{Options: Options{Strict: true}}).MapSourcesToStruct([]map[string]any{
		{"private": "first"},
		{"name": "second"},
	}, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "second" || got.private != "preserved" {
		t.Fatalf("mapped config = %#v, want overridden Name and unchanged private field", got)
	}
}
