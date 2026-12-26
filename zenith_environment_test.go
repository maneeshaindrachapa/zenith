package zenith

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type envTextList []string

// UnmarshalText decodes a semicolon-separated list for the environment tests.
func (list *envTextList) UnmarshalText(text []byte) error {
	*list = strings.Split(string(text), ";")
	return nil
}

// TestEnvironmentOverrides checks that opted-in environment values are applied
// after every file or byte source but before defaults and validation.
func TestEnvironmentOverrides(t *testing.T) {
	t.Setenv("ZENITHTEST_NAME", "environment")
	t.Setenv("ZENITHTEST_SERVICE_PORT", "9000")
	t.Setenv("ZENITHTEST_DATABASE__HOST", "env-db")
	t.Setenv("ZENITHTEST_ENABLED", "true")
	t.Setenv("ZENITHTEST_TIMEOUT", "5s")
	t.Setenv("ZENITHTEST_HOSTS", `["env-a","env-b"]`)
	t.Setenv("ZENITHTEST_UNRELATED", "ignored")
	t.Setenv("OTHER_NAME", "wrong")

	type database struct {
		Host string `json:"host" required:"true"`
		Port int    `json:"port"`
	}
	type config struct {
		Name     string        `json:"name" required:"true"`
		Port     int           `json:"port" env:"SERVICE_PORT"`
		Enabled  bool          `json:"enabled"`
		Timeout  time.Duration `json:"timeout"`
		Hosts    []string      `json:"hosts"`
		Database database      `json:"database"`
	}
	base := []byte(`{"name":"file","port":8000,"database":{"host":"file-db","port":5432}}`)
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, base, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		load func(*config, ...Option) error
	}{
		{"Load", func(c *config, opts ...Option) error { return Load(path, c, opts...) }},
		{"Decode", func(c *config, opts ...Option) error { return Decode(base, "json", c, opts...) }},
		{"LoadSources", func(c *config, opts ...Option) error {
			return LoadSources([]Source{FileSource(path), BytesSource([]byte(`{"port":8500}`), "json")}, c, opts...)
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var got config
			if err := tt.load(&got, WithEnvPrefix("ZENITHTEST"), WithStrictMapping()); err != nil {
				t.Fatal(err)
			}
			if got.Name != "environment" || got.Port != 9000 || !got.Enabled || got.Timeout != 5*time.Second ||
				len(got.Hosts) != 2 || got.Hosts[0] != "env-a" || got.Hosts[1] != "env-b" ||
				got.Database != (database{Host: "env-db", Port: 5432}) {
				t.Fatalf("unexpected config: %#v", got)
			}
		})
	}
	var withoutOption config
	if err := Load(path, &withoutOption); err != nil {
		t.Fatal(err)
	}
	if withoutOption.Name != "file" || withoutOption.Port != 8000 {
		t.Fatalf("environment was applied without opting in: %#v", withoutOption)
	}
}

// TestEnvironmentOverrideErrors checks invalid settings and ambiguous aliases.
func TestEnvironmentOverrideErrors(t *testing.T) {
	t.Run("empty prefix", func(t *testing.T) {
		var got struct{ Port int }
		if err := Decode([]byte(`{}`), "json", &got, WithEnvPrefix("")); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("error = %v, want ErrInvalidValue", err)
		}
	})
	t.Run("invalid value", func(t *testing.T) {
		t.Setenv("ZENITHBAD_PORT", "not-a-number")
		var got struct{ Port int }
		if err := Decode([]byte(`{"port":80}`), "json", &got, WithEnvPrefix("ZENITHBAD_")); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("error = %v, want ErrInvalidValue", err)
		}
	})
	t.Run("ambiguous aliases", func(t *testing.T) {
		t.Setenv("ZENITHAMBIG_PORT", "1")
		t.Setenv("ZENITHAMBIG_SERVICE_PORT", "2")
		var got struct {
			Port int `env:"SERVICE_PORT"`
		}
		if err := Decode([]byte(`{}`), "json", &got, WithEnvPrefix("ZENITHAMBIG")); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("error = %v, want ErrInvalidValue", err)
		}
	})
	t.Run("invalid array", func(t *testing.T) {
		t.Setenv("ZENITHARRAY_HOSTS", "not-json")
		var got struct{ Hosts []string }
		if err := Decode([]byte(`{"hosts":["file"]}`), "json", &got, WithEnvPrefix("ZENITHARRAY")); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("error = %v, want ErrInvalidValue", err)
		}
	})
	t.Run("conflicting object and field", func(t *testing.T) {
		t.Setenv("ZENITHCONFLICT_DATABASE", "wrong")
		t.Setenv("ZENITHCONFLICT_DATABASE__HOST", "host")
		var got struct{ Database struct{ Host string } }
		if err := Decode([]byte(`{}`), "json", &got, WithEnvPrefix("ZENITHCONFLICT")); !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("error = %v, want ErrInvalidValue", err)
		}
	})
	t.Run("ambiguous input aliases", func(t *testing.T) {
		t.Setenv("ZENITHINPUT_NAME", "env")
		var got struct {
			Name string `env:"SERVICE_NAME"`
		}
		err := Decode([]byte(`{"name":"a","SERVICE_NAME":"b"}`), "json", &got, WithEnvPrefix("ZENITHINPUT"))
		if !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("error = %v, want ErrInvalidValue", err)
		}
	})
}

// TestEnvironmentNestedPointers checks aliases and pointer allocation without
// losing other fields supplied by a file.
func TestEnvironmentNestedPointers(t *testing.T) {
	t.Setenv("ZENITHPOINTER_DB__DB_HOST", "environment")
	t.Setenv("ZENITHPOINTER_DATABASE__PORT", "9000")
	type database struct {
		Host string `json:"host" env:"DB_HOST"`
		Port int    `json:"port"`
	}
	var got struct {
		Database *database `json:"database" env:"DB"`
	}
	err := Decode([]byte(`{"database":{"host":"file","port":5432}}`), "json", &got, WithEnvPrefix("ZENITHPOINTER"), WithStrictMapping())
	if err != nil {
		t.Fatal(err)
	}
	if got.Database == nil || *got.Database != (database{Host: "environment", Port: 9000}) {
		t.Fatalf("unexpected database: %#v", got.Database)
	}
}

// TestEnvironmentTextUnmarshalerReceivesRawValue checks custom slice decoding.
func TestEnvironmentTextUnmarshalerReceivesRawValue(t *testing.T) {
	t.Setenv("ZENITHTEXT_HOSTS", "first;second")
	var got struct{ Hosts envTextList }
	if err := Decode([]byte(`{}`), "json", &got, WithEnvPrefix("ZENITHTEXT")); err != nil {
		t.Fatal(err)
	}
	if len(got.Hosts) != 2 || got.Hosts[0] != "first" || got.Hosts[1] != "second" {
		t.Fatalf("hosts = %#v, want first and second", got.Hosts)
	}
}

// TestEnvironmentBeforeValidation verifies required values and defaults are
// resolved after the environment is merged, with one validation call.
func TestEnvironmentBeforeValidation(t *testing.T) {
	t.Setenv("ZENITHVALID_NAME", "from-env")
	t.Setenv("ZENITHVALID_DATABASE__HOST", "from-env")
	var got mergedConfig
	if err := LoadSources([]Source{BytesSource([]byte(`{}`), "json")}, &got, WithEnvPrefix("ZENITHVALID")); err != nil {
		t.Fatal(err)
	}
	if got.Name != "from-env" || got.Database.Host != "from-env" ||
		got.Timeout != 30 || got.Database.Port != 5432 || got.validations != 1 {
		t.Fatalf("unexpected configuration: %#v", got)
	}
}

// TestEnvironmentEmptyOverrideUsesMappingOptions checks explicit empty values
// retain the same meaning as empty values from other sources.
func TestEnvironmentEmptyOverrideUsesMappingOptions(t *testing.T) {
	t.Setenv("ZENITHEMPTY_NAME", "")
	type config struct{ Name string }
	var got config
	if err := Decode([]byte(`{"name":"file"}`), "json", &got, WithEnvPrefix("ZENITHEMPTY")); err != nil {
		t.Fatal(err)
	}
	if got.Name != "" {
		t.Fatalf("Name = %q, want empty", got.Name)
	}
	got.Name = "existing"
	if err := Decode([]byte(`{"name":"file"}`), "json", &got, WithEnvPrefix("ZENITHEMPTY"), WithPreserveExistingOnEmpty()); err != nil {
		t.Fatal(err)
	}
	if got.Name != "existing" {
		t.Fatalf("Name = %q, want existing", got.Name)
	}
}
