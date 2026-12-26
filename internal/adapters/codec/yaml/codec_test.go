package yaml

import (
	"bytes"
	stderrors "errors"
	"reflect"
	"strings"
	"testing"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

func TestEndecEncode(t *testing.T) {
	encoded, err := (Endec{}).Encode(map[string]any{
		"enabled": true,
		"hosts":   []string{"localhost", "example.com"},
		"name":    "Zenith",
		"port":    8080,
		"database": map[string]any{
			"host":            "db.local",
			"max_connections": 10,
		},
	})
	if err != nil {
		t.Fatalf("Encode() returned error: %v", err)
	}

	output := string(encoded)
	for _, want := range []string{
		"enabled: true",
		"hosts:",
		"- localhost",
		"name: Zenith",
		"port: 8080",
		"database:",
		"host: db.local",
		"  max_connections: 10",
	} {
		if !strings.Contains(output, want) {
			t.Fatalf("Encode() = %q, want containing %q", output, want)
		}
	}
}

func TestEndecDecode(t *testing.T) {
	input := []byte(`
# app config
name: "Zenith"
port: 8080
enabled: true
hosts: ["localhost", "example.com"]
database:
  host: "db.local"
  max_connections: 10
`)

	var got map[string]any
	if err := (Endec{}).Decode(input, &got); err != nil {
		t.Fatalf("Decode() returned error: %v", err)
	}

	want := map[string]any{
		"name":    "Zenith",
		"port":    8080,
		"enabled": true,
		"hosts":   []any{"localhost", "example.com"},
		"database": map[string]any{
			"host":            "db.local",
			"max_connections": 10,
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Decode() = %#v, want %#v", got, want)
	}
}

func TestEndecRoundTrip(t *testing.T) {
	codec := Endec{}
	input := map[string]any{
		"name":   "Zenith",
		"ratio":  1.5,
		"flags":  []any{true, "stable"},
		"nested": map[string]any{"enabled": true},
	}

	encoded, err := codec.Encode(input)
	if err != nil {
		t.Fatalf("Encode() returned error: %v", err)
	}

	var decoded map[string]any
	if err := codec.Decode(encoded, &decoded); err != nil {
		t.Fatalf("Decode() returned error: %v", err)
	}

	if !reflect.DeepEqual(decoded, input) {
		t.Fatalf("round trip = %#v, want %#v", decoded, input)
	}
}

func TestEndecErrors(t *testing.T) {
	if _, err := (Endec{}).Encode(map[string]any{"unsupported": func() {}}); err == nil {
		t.Fatal("Encode() returned nil error for unsupported value")
	} else {
		assertConfigError(t, err, zenitherrors.ErrEncode)
	}

	for _, input := range [][]byte{
		[]byte("name:\n\tvalue"),
		[]byte("name \"Zenith\""),
		[]byte("name: \"unterminated"),
	} {
		if err := (Endec{}).Decode(input, new(map[string]any)); err == nil {
			t.Fatalf("Decode(%q) returned nil error", input)
		} else {
			assertConfigError(t, err, zenitherrors.ErrDecode)
		}
	}

	if err := (Endec{}).Decode([]byte("name: Zenith"), nil); err == nil {
		t.Fatal("Decode() returned nil error for nil destination")
	} else {
		assertConfigError(t, err, zenitherrors.ErrDecode)
	}
	err := (Endec{}).Decode([]byte("nested: [1,"), new(map[string]any))
	assertConfigError(t, err, zenitherrors.ErrDecode)
	var configErr *zenitherrors.ConfigError
	if !stderrors.As(err, &configErr) || configErr.Cause() == nil {
		t.Fatalf("Decode() error = %v, want preserved YAML cause", err)
	}
}

func assertConfigError(t *testing.T, err error, kind error) {
	t.Helper()
	if !stderrors.Is(err, kind) {
		t.Fatalf("error = %v, want %v", err, kind)
	}
	var configErr *zenitherrors.ConfigError
	if !stderrors.As(err, &configErr) {
		t.Fatalf("error = %v, want ConfigError", err)
	}
}

func TestEndecDecodeStandardYAMLSyntax(t *testing.T) {
	input := []byte(`
name: 'Zenith' # inline comment
services:
  - name: api
    ports:
      - 8080
      - 8081
`)

	var got map[string]any
	if err := (Endec{}).Decode(input, &got); err != nil {
		t.Fatalf("Decode() returned error: %v", err)
	}
	if got["name"] != "Zenith" {
		t.Fatalf("name = %#v, want %q", got["name"], "Zenith")
	}
	services, ok := got["services"].([]any)
	if !ok || len(services) != 1 {
		t.Fatalf("services = %#v, want one service", got["services"])
	}
}

func FuzzEndecDecode(f *testing.F) {
	for _, input := range []string{
		"",
		"{}",
		"name: Zenith\nports: [8080, 8081]\nenabled: true",
		"base: &base {host: localhost}\nserver: {<<: *base, port: 8080}",
		"ratio: .nan\ndate: 2026-12-26",
		"message: |\n  hello\n  world\n",
		"0: |\n\n 00",
		"[]",
		"broken: [1,",
		"duplicate: 1\nduplicate: 2",
	} {
		f.Add([]byte(input))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		codec := Endec{}
		var decoded map[string]any
		if err := codec.Decode(data, &decoded); err != nil {
			assertConfigError(t, err, zenitherrors.ErrDecode)
			return
		}
		encoded, err := codec.Encode(decoded)
		if err != nil {
			t.Fatalf("Encode() after successful Decode(): %v", err)
		}
		var repeated map[string]any
		if err := codec.Decode(data, &repeated); err != nil {
			t.Fatalf("repeated Decode() returned error: %v", err)
		}
		reencoded, err := codec.Encode(repeated)
		if err != nil {
			t.Fatalf("Encode() of repeated decoded values: %v", err)
		}
		if !bytes.Equal(encoded, reencoded) {
			t.Fatalf("repeated Decode() changed values: %q != %q", encoded, reencoded)
		}
	})
}
