package zenith

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

type mergedConfig struct {
	Name     string   `json:"name" required:"true"`
	Port     int      `json:"port" env:"SERVICE_PORT"`
	Timeout  int      `json:"timeout" default:"30"`
	Hosts    []string `json:"hosts"`
	Database struct {
		Host string `json:"host" required:"true"`
		Port int    `json:"port" default:"5432"`
	} `json:"database"`
	validations int
}

// Validate counts validation calls and rejects incomplete configurations.
func (c *mergedConfig) Validate() error {
	c.validations++
	if c.Name == "" || c.Database.Host == "" {
		return errors.New("incomplete config")
	}
	return nil
}

// TestLoadSourcesMergesBeforeMapping checks ordered cross-format merging and one validation pass.
func TestLoadSourcesMergesBeforeMapping(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "base.json")
	base := `{"name":"base","port":8000,"hosts":["a","b"],"database":{"host":"db","port":1000}}`
	if err := os.WriteFile(path, []byte(base), 0o600); err != nil {
		t.Fatal(err)
	}
	sources := []Source{
		FileSource(path),
		BytesSource([]byte("NAME=override\nSERVICE_PORT=9000\n"), "env"),
		BytesSource([]byte("database:\n  port: 2000\nhosts: [c]\n"), "yaml"),
	}
	var got mergedConfig
	if err := LoadSources(sources, &got, WithStrictMapping()); err != nil {
		t.Fatal(err)
	}
	if got.Name != "override" || got.Port != 9000 || got.Timeout != 30 ||
		got.Database.Host != "db" || got.Database.Port != 2000 ||
		!reflect.DeepEqual(got.Hosts, []string{"c"}) || got.validations != 1 {
		t.Fatalf("unexpected merged config: %#v", got)
	}
}

// TestLoadSourcesDefaultsAndRequiredAcrossSources checks defaults and required fields after merging.
func TestLoadSourcesDefaultsAndRequiredAcrossSources(t *testing.T) {
	sources := []Source{
		BytesSource([]byte(`{"name":"app"}`), "json"),
		BytesSource([]byte("[database]\nhost = \"db\"\n"), "toml"),
	}
	var got mergedConfig
	if err := LoadSources(sources, &got); err != nil {
		t.Fatal(err)
	}
	if got.Timeout != 30 || got.Database.Port != 5432 || got.validations != 1 {
		t.Fatalf("defaults or validation incorrect: %#v", got)
	}
}

// TestLoadSourcesEmptyAndNullOverride checks empty and null values against mapping options.
func TestLoadSourcesEmptyAndNullOverride(t *testing.T) {
	type config struct {
		Name string `json:"name" default:"default"`
	}
	for _, tt := range []struct {
		name string
		data string
		opts []Option
		want string
	}{
		{name: "empty", data: `{"name":""}`, want: ""},
		{name: "empty preserved", data: `{"name":""}`, opts: []Option{WithPreserveExistingOnEmpty()}, want: "existing"},
		{name: "null", data: `{"name":null}`, want: "existing"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got := config{Name: "existing"}
			err := LoadSources([]Source{
				BytesSource([]byte(`{"name":"base"}`), "json"),
				BytesSource([]byte(tt.data), "json"),
			}, &got, tt.opts...)
			if err != nil {
				t.Fatal(err)
			}
			if got.Name != tt.want {
				t.Fatalf("Name = %q, want %q", got.Name, tt.want)
			}
		})
	}
}

// TestLoadSourcesErrorsDoNotMapPartialInput checks source errors leave the target untouched.
func TestLoadSourcesErrorsDoNotMapPartialInput(t *testing.T) {
	tests := []struct {
		name    string
		sources []Source
		want    error
	}{
		{name: "no sources", want: ErrInvalidValue},
		{name: "invalid source", sources: []Source{{}}, want: ErrInvalidValue},
		{name: "missing extension", sources: []Source{FileSource("config")}, want: ErrMissingExtension},
		{name: "missing file", sources: []Source{FileSource(filepath.Join(t.TempDir(), "missing.json"))}, want: ErrReadFile},
		{name: "unsupported format", sources: []Source{BytesSource([]byte("{}"), "xml")}, want: ErrUnsupportedFormat},
		{name: "malformed second source", sources: []Source{
			BytesSource([]byte(`{"name":"changed"}`), "json"),
			BytesSource([]byte(`{`), "json"),
		}, want: ErrDecode},
		{name: "ambiguous aliases", sources: []Source{
			BytesSource([]byte(`{"port":1,"SERVICE_PORT":2}`), "json"),
		}, want: ErrInvalidValue},
		{name: "ambiguous normalized nested keys", sources: []Source{
			BytesSource([]byte(`{"database":{"host":"a","HOST":"b"}}`), "json"),
		}, want: ErrInvalidValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mergedConfig{Name: "existing"}
			err := LoadSources(tt.sources, &got)
			if !errors.Is(err, tt.want) {
				t.Fatalf("LoadSources() error = %v, want %v", err, tt.want)
			}
			if got.Name != "existing" || got.validations != 0 {
				t.Fatalf("target changed before all sources were decoded: %#v", got)
			}
			if len(tt.sources) > 0 && !strings.Contains(err.Error(), "source ") {
				t.Fatalf("missing source context: %v", err)
			}
		})
	}
}

// TestLoadSourcesStrictMappingAndValidation checks strict, required, and validation errors.
func TestLoadSourcesStrictMappingAndValidation(t *testing.T) {
	t.Run("unknown field", func(t *testing.T) {
		var got mergedConfig
		err := LoadSources([]Source{BytesSource([]byte(`{"name":"ok","database":{"host":"db","extra":1}}`), "json")}, &got, WithStrictMapping())
		if !errors.Is(err, ErrUnknownField) {
			t.Fatalf("error = %v, want ErrUnknownField", err)
		}

	})
	t.Run("required field", func(t *testing.T) {
		var got mergedConfig
		err := LoadSources([]Source{BytesSource([]byte(`{"database":{"host":"db"}}`), "json")}, &got)
		if !errors.Is(err, ErrRequiredField) {
			t.Fatalf("error = %v, want ErrRequiredField", err)
		}
	})
	t.Run("validation error", func(t *testing.T) {
		var got mergedConfig
		err := LoadSources([]Source{BytesSource([]byte(`{"name":"ok"}`), "json")}, &got)
		if !errors.Is(err, ErrValidation) || got.validations != 1 {
			t.Fatalf("error = %v, validations = %d", err, got.validations)
		}
	})
}

// TestLoadSourcesReplacesObjectAndNestedAliases checks nested alias merging and value replacement.
func TestLoadSourcesReplacesObjectAndNestedAliases(t *testing.T) {
	type database struct {
		Host string `json:"host" env:"DB_HOST"`
		Port int    `json:"port"`
	}
	type config struct {
		Database *database `json:"database" env:"DB"`
	}
	t.Run("nested aliases", func(t *testing.T) {
		var got config
		err := LoadSources([]Source{
			BytesSource([]byte(`{"database":{"host":"old","port":5432}}`), "json"),
			BytesSource([]byte(`{"DB":{"DB_HOST":"new"}}`), "json"),
		}, &got, WithStrictMapping())
		if err != nil {
			t.Fatal(err)
		}
		if got.Database == nil || *got.Database != (database{Host: "new", Port: 5432}) {
			t.Fatalf("unexpected database: %#v", got.Database)
		}
	})
	t.Run("object replaced with null", func(t *testing.T) {
		got := config{Database: &database{Host: "existing", Port: 4}}
		err := LoadSources([]Source{
			BytesSource([]byte(`{"database":{"host":"old"}}`), "json"),
			BytesSource([]byte(`{"database":null}`), "json"),
		}, &got)
		if err != nil {
			t.Fatal(err)
		}
		if got.Database == nil || *got.Database != (database{Host: "existing", Port: 4}) {
			t.Fatalf("null should preserve the existing field: %#v", got.Database)
		}
	})
	t.Run("scalar replaced with object", func(t *testing.T) {
		var got config
		err := LoadSources([]Source{
			BytesSource([]byte(`{"database":"invalid"}`), "json"),
			BytesSource([]byte(`{"database":{"host":"new"}}`), "json"),
		}, &got)
		if err != nil {
			t.Fatal(err)
		}
		if got.Database == nil || got.Database.Host != "new" {
			t.Fatalf("unexpected database: %#v", got.Database)
		}
	})
}
