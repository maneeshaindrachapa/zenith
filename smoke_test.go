package zenith_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maneeshaindrachapa/zenith"
)

type smokeConfig struct {
	Name     string        `json:"name" required:"true"`
	Port     int           `json:"port"`
	Timeout  time.Duration `json:"timeout" default:"5s"`
	Database struct {
		Host string `json:"host" required:"true"`
		Port int    `json:"port"`
	} `json:"database"`
	validations int
}

// Validate checks the final configuration and records the number of calls.
func (c *smokeConfig) Validate() error {
	c.validations++
	if c.Port <= 0 {
		return errors.New("port must be positive")
	}
	return nil
}

// TestSmokeLoadSourcesWithEnvironment exercises file decoding, source merging,
// environment precedence, defaults, and validation through the public API.
func TestSmokeLoadSourcesWithEnvironment(t *testing.T) {
	t.Setenv("ZENITH_SMOKE_PORT", "9000")
	t.Setenv("ZENITH_SMOKE_DATABASE__HOST", "environment-db")
	path := filepath.Join(t.TempDir(), "config.yaml")
	data := []byte("name: service\nport: 8000\ndatabase:\n  host: file-db\n  port: 5432\n")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	var got smokeConfig
	err := zenith.LoadSources([]zenith.Source{
		zenith.FileSource(path),
		zenith.BytesSource([]byte("port = 8500\n"), "toml"),
	}, &got, zenith.WithEnvPrefix("ZENITH_SMOKE"), zenith.WithStrictMapping())
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "service" || got.Port != 9000 || got.Timeout != 5*time.Second ||
		got.Database.Host != "environment-db" || got.Database.Port != 5432 || got.validations != 1 {
		t.Fatalf("unexpected configuration: %#v", got)
	}
}

// TestSmokeMissingFileWithEnvironment verifies that a read failure prevents
// environment overrides and validation from touching the target.
func TestSmokeMissingFileWithEnvironment(t *testing.T) {
	t.Setenv("ZENITH_SMOKE_MISSING_PORT", "9000")
	got := smokeConfig{Name: "existing", Port: 1234}
	path := filepath.Join(t.TempDir(), "missing.json")
	err := zenith.LoadSources([]zenith.Source{zenith.FileSource(path)}, &got, zenith.WithEnvPrefix("ZENITH_SMOKE_MISSING"))
	if !errors.Is(err, zenith.ErrReadFile) {
		t.Fatalf("error = %v, want ErrReadFile", err)
	}
	if got.Name != "existing" || got.Port != 1234 || got.validations != 0 {
		t.Fatalf("target changed after file error: %#v", got)
	}
}

// TestSmokeInvalidEnvironmentValue verifies that public loading reports a
// conversion error before invoking configuration validation.
func TestSmokeInvalidEnvironmentValue(t *testing.T) {
	t.Setenv("ZENITH_SMOKE_INVALID_PORT", "invalid")
	path := filepath.Join(t.TempDir(), "config.json")
	data := []byte(`{"name":"service","port":8000,"database":{"host":"file-db"}}`)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	var got smokeConfig
	err := zenith.Load(path, &got, zenith.WithEnvPrefix("ZENITH_SMOKE_INVALID"))
	var configErr *zenith.ConfigError
	if !errors.Is(err, zenith.ErrInvalidValue) || !errors.As(err, &configErr) || configErr.FieldPath() != "port" {
		t.Fatalf("error = %v, want invalid port", err)
	}
	if got.validations != 0 {
		t.Fatalf("validation called after mapping error: %d", got.validations)
	}
}
