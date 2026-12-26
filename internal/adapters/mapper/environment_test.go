package mapper

import (
	"errors"
	"reflect"
	"testing"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

// TestEnvironmentPointerSlice verifies JSON arrays override pointer-valued slices.
func TestEnvironmentPointerSlice(t *testing.T) {
	t.Setenv("ZENITH_UNIT_HOSTS", `["env-a","env-b"]`)
	type config struct {
		Hosts *[]string `json:"hosts"`
	}
	var got config
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT"}}).
		MapToStruct(map[string]any{"hosts": []any{"file"}}, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Hosts == nil || !reflect.DeepEqual(*got.Hosts, []string{"env-a", "env-b"}) {
		t.Fatalf("hosts = %#v, want environment values", got.Hosts)
	}
}

// TestEnvironmentNoMatchingFields verifies unmatched names do not affect mapping.
func TestEnvironmentNoMatchingFields(t *testing.T) {
	t.Setenv("ZENITH_UNIT_UNKNOWN", "ignored")
	type config struct{ Name string }
	var got config
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT", Strict: true}}).
		MapToStruct(map[string]any{"name": "file"}, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "file" {
		t.Fatalf("name = %q, want file", got.Name)
	}
}

// TestEnvironmentDoesNotModifySources checks recursive overrides leave the
// caller's decoded maps unchanged.
func TestEnvironmentDoesNotModifySources(t *testing.T) {
	t.Setenv("ZENITH_UNIT_DATABASE__HOST", "environment")
	type database struct{ Host string }
	type config struct{ Database database }
	input := map[string]any{"database": map[string]any{"host": "file"}}
	want := map[string]any{"database": map[string]any{"host": "file"}}
	var got config
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT"}}).
		MapToStruct(input, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Database.Host != "environment" || !reflect.DeepEqual(input, want) {
		t.Fatalf("config = %#v, input = %#v", got, input)
	}
}

// TestEnvironmentFieldNameShadowedByAlias verifies the selected environment
// alias updates the intended field rather than an earlier field.
func TestEnvironmentFieldNameShadowedByAlias(t *testing.T) {
	t.Setenv("ZENITH_UNIT_REAL_B", "environment")
	type config struct {
		A string `env:"B"`
		B string `env:"REAL_B"`
	}
	var got config
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT"}}).
		MapToStruct(map[string]any{"a": "file"}, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.A != "file" || got.B != "environment" {
		t.Fatalf("config = %#v, want file A and environment B", got)
	}
}

// TestEnvironmentRejectsDuplicateFieldAliases verifies conflicting names do not
// silently choose one of two values.
func TestEnvironmentRejectsDuplicateFieldAliases(t *testing.T) {
	t.Setenv("ZENITH_UNIT_A", "first")
	t.Setenv("ZENITH_UNIT_B", "second")
	type config struct {
		A string `env:"B"`
	}
	var got config
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT"}}).
		MapToStruct(nil, &got)
	if !errors.Is(err, zenitherrors.ErrInvalidValue) {
		t.Fatalf("error = %v, want invalid value", err)
	}
}

// TestEnvironmentRejectsInvalidPrefixes verifies unusable prefixes are
// rejected without changing the target.
func TestEnvironmentRejectsInvalidPrefixes(t *testing.T) {
	for _, prefix := range []string{"", " ", "BAD=PREFIX"} {
		t.Run(prefix, func(t *testing.T) {
			got := struct{ Name string }{Name: "existing"}
			err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: prefix}}).
				MapToStruct(map[string]any{"name": "file"}, &got)
			if !errors.Is(err, zenitherrors.ErrInvalidValue) || got.Name != "existing" {
				t.Fatalf("error = %v, config = %#v", err, got)
			}
		})
	}
}

// TestEnvironmentRejectsNullArray verifies slices require an actual JSON array.
func TestEnvironmentRejectsNullArray(t *testing.T) {
	t.Setenv("ZENITH_UNIT_HOSTS", "null")
	got := struct{ Hosts []string }{Hosts: []string{"existing"}}
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT"}}).
		MapToStruct(map[string]any{"hosts": []any{"file"}}, &got)
	if !errors.Is(err, zenitherrors.ErrInvalidValue) || !reflect.DeepEqual(got.Hosts, []string{"existing"}) {
		t.Fatalf("error = %v, hosts = %#v", err, got.Hosts)
	}
}
