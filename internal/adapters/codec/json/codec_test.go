package json

import (
	"bytes"
	stdjson "encoding/json"
	stderrors "errors"
	"reflect"
	"testing"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

func TestEndecEncode(t *testing.T) {
	encoded, err := (Endec{}).Encode(map[string]any{
		"name":  "Zenith",
		"count": 2,
	})
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	var decoded map[string]any
	if err := stdjson.Unmarshal(encoded, &decoded); err != nil {
		t.Fatalf("encoded data is invalid JSON: %v", err)
	}
	if decoded["name"] != "Zenith" || decoded["count"] != float64(2) {
		t.Fatalf("encoded data = %#v", decoded)
	}
}

func TestEndecDecode(t *testing.T) {
	want := map[string]any{
		"name":    "Zenith",
		"enabled": true,
		"nested":  map[string]any{"version": float64(1)},
		"hosts":   []any{"localhost", "example.com"},
	}
	var got map[string]any

	if err := (Endec{}).Decode([]byte(`{"name":"Zenith","enabled":true,"nested":{"version":1},"hosts":["localhost","example.com"]}`), &got); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Decode() = %#v, want %#v", got, want)
	}
}

func TestEndecRoundTrip(t *testing.T) {
	input := map[string]any{
		"name":   "Zenith",
		"nested": map[string]any{"version": 1},
		"hosts":  []any{"a", "b"},
	}

	encoded, err := (Endec{}).Encode(input)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	var decoded map[string]any
	if err := (Endec{}).Decode(encoded, &decoded); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	want := map[string]any{
		"name":   "Zenith",
		"nested": map[string]any{"version": float64(1)},
		"hosts":  []any{"a", "b"},
	}
	if !reflect.DeepEqual(decoded, want) {
		t.Fatalf("round trip = %#v, want %#v", decoded, want)
	}
}

func TestEndecErrors(t *testing.T) {
	if _, err := (Endec{}).Encode(map[string]any{"channel": make(chan int)}); err == nil {
		t.Error("Encode() expected an error for an unsupported value")
	} else {
		assertConfigError(t, err, zenitherrors.ErrEncode)
	}

	if err := (Endec{}).Decode([]byte(`{"invalid"}`), new(map[string]any)); err == nil {
		t.Error("Decode() expected an error for invalid JSON")
	} else {
		assertConfigError(t, err, zenitherrors.ErrDecode)
		var configErr *zenitherrors.ConfigError
		if !stderrors.As(err, &configErr) || configErr.Cause() == nil {
			t.Fatalf("Decode() error = %v, want preserved JSON cause", err)
		}
	}
	if err := (Endec{}).Decode([]byte(`{}`), nil); err == nil {
		t.Error("Decode() expected an error for a nil destination")
	} else {
		assertConfigError(t, err, zenitherrors.ErrDecode)
	}
	err := (Endec{}).Decode([]byte(`{"nested":[1,}`), new(map[string]any))
	assertConfigError(t, err, zenitherrors.ErrDecode)
	var configErr *zenitherrors.ConfigError
	if !stderrors.As(err, &configErr) || configErr.Cause() == nil {
		t.Fatalf("Decode() error = %v, want preserved JSON cause", err)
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

func FuzzEndecDecode(f *testing.F) {
	for _, input := range []string{
		`{}`,
		`null`,
		`{"name":"Zenith","nested":{"ports":[8080,8081]},"enabled":true}`,
		`{"message":"quote \" slash \\ newline \n","empty":null}`,
		`{"count":9007199254740991,"ratio":1.5}`,
		``,
		`[]`,
		`{"broken":[1,}`,
		`{"duplicate":1,"duplicate":2}`,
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
		var roundTrip map[string]any
		if err := codec.Decode(encoded, &roundTrip); err != nil {
			t.Fatalf("Decode() of encoded values: %v", err)
		}
		reencoded, err := codec.Encode(roundTrip)
		if err != nil {
			t.Fatalf("Encode() of round-trip values: %v", err)
		}
		if !bytes.Equal(encoded, reencoded) {
			t.Fatalf("round trip changed encoded values: %q != %q", encoded, reencoded)
		}
	})
}
