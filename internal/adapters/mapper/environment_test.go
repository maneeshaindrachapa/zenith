package mapper

import (
	"errors"
	"os"
	"reflect"
	"strings"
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

// TestRegressionEnvironmentFieldNameShadowedByAlias verifies the selected environment
// alias updates the intended field rather than an earlier field.
func TestRegressionEnvironmentFieldNameShadowedByAlias(t *testing.T) {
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

// TestRegressionEnvironmentReadsCurrentValues verifies each mapping reads the current
// process environment, including removal of an earlier override.
func TestRegressionEnvironmentReadsCurrentValues(t *testing.T) {
	const key = "ZENITH_UNIT_REFRESH_NAME"
	t.Setenv(key, "first")
	mapper := Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT_REFRESH"}}
	input := map[string]any{"name": "file"}
	for _, want := range []string{"first", "second", "file"} {
		var got struct{ Name string }
		if err := mapper.MapToStruct(input, &got); err != nil {
			t.Fatal(err)
		}
		if got.Name != want {
			t.Fatalf("name = %q, want %q", got.Name, want)
		}
		switch want {
		case "first":
			t.Setenv(key, "second")
		case "second":
			if err := os.Unsetenv(key); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// TestRegressionEnvironmentIgnoresExcludedFields checks that private and excluded fields
// cannot be overridden, even when strict mapping is enabled.
func TestRegressionEnvironmentIgnoresExcludedFields(t *testing.T) {
	t.Setenv("ZENITH_UNIT_FILTER_PRIVATE", "changed")
	t.Setenv("ZENITH_UNIT_FILTER_IGNORED", "changed")
	t.Setenv("ZENITH_UNIT_FILTER_NAME", "environment")
	got := struct {
		private string
		Ignored string `json:"-"`
		Name    string
	}{private: "private", Ignored: "ignored"}
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT_FILTER", Strict: true}}).
		MapToStruct(nil, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.private != "private" || got.Ignored != "ignored" || got.Name != "environment" {
		t.Fatalf("unexpected config: %#v", got)
	}
}

// TestRegressionEnvironmentNestedAliasConflict verifies duplicate nested overrides fail
// before changing the target.
func TestRegressionEnvironmentNestedAliasConflict(t *testing.T) {
	t.Setenv("ZENITH_UNIT_NESTED_DATABASE__HOST", "first")
	t.Setenv("ZENITH_UNIT_NESTED_DB__DB_HOST", "second")
	type database struct {
		Host string `json:"host" env:"DB_HOST"`
	}
	got := struct {
		Database database `json:"database" env:"DB"`
	}{Database: database{Host: "existing"}}
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_UNIT_NESTED"}}).
		MapToStruct(map[string]any{"database": map[string]any{"host": "file"}}, &got)
	if !errors.Is(err, zenitherrors.ErrInvalidValue) || got.Database.Host != "existing" {
		t.Fatalf("error = %v, database = %#v", err, got.Database)
	}
}

// TestRegressionEnvironmentPrefixBoundary prevents similarly named variables
// from being treated as members of the configured prefix.
func TestRegressionEnvironmentPrefixBoundary(t *testing.T) {
	t.Setenv("ZENITH_BOUNDARY_NAME", "environment")
	t.Setenv("ZENITH_BOUNDARYPORT", "9999")
	got := struct {
		Name string
		Port int
	}{}
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_BOUNDARY", Strict: true}}).
		MapToStruct(map[string]any{"name": "file", "port": 8000}, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "environment" || got.Port != 8000 {
		t.Fatalf("unexpected config: %#v", got)
	}
}

// TestRegressionEnvironmentInvalidNestedArray verifies that an invalid nested
// override reports its path without exposing the value or changing the target.
func TestRegressionEnvironmentInvalidNestedArray(t *testing.T) {
	const invalidValue = "private-not-an-array"
	t.Setenv("ZENITH_ARRAY_DATABASE__PORTS", invalidValue)
	got := struct {
		Database struct {
			Ports []int `json:"ports"`
		} `json:"database"`
	}{}
	got.Database.Ports = []int{1234}
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_ARRAY"}}).
		MapToStruct(map[string]any{"database": map[string]any{"ports": []any{5432}}}, &got)
	var configErr *zenitherrors.ConfigError
	if !errors.Is(err, zenitherrors.ErrInvalidValue) || !errors.As(err, &configErr) {
		t.Fatalf("error = %v, want structured invalid value", err)
	}
	if !strings.EqualFold(configErr.FieldPath(), "database.ports") || strings.Contains(err.Error(), invalidValue) {
		t.Fatalf("unexpected error details: %v", err)
	}
	if !reflect.DeepEqual(got.Database.Ports, []int{1234}) {
		t.Fatalf("target changed: %#v", got.Database.Ports)
	}
}

// TestRegressionEnvironmentOverridesReplacedObject checks that a nested
// override can replace a null value without reviving an earlier object.
func TestRegressionEnvironmentOverridesReplacedObject(t *testing.T) {
	t.Setenv("ZENITH_NULL_DATABASE__HOST", "environment")
	type database struct {
		Host string `json:"host"`
		Port int    `json:"port" default:"5432"`
	}
	var got struct {
		Database *database `json:"database"`
	}
	err := (Reflect{Options: Options{Environment: true, EnvironmentPrefix: "ZENITH_NULL", Strict: true}}).
		MapSourcesToStruct([]map[string]any{
			{"database": map[string]any{"host": "file", "port": 1000}},
			{"database": nil},
		}, &got)
	if err != nil {
		t.Fatal(err)
	}
	if got.Database == nil || *got.Database != (database{Host: "environment", Port: 5432}) {
		t.Fatalf("unexpected database: %#v", got.Database)
	}
}
