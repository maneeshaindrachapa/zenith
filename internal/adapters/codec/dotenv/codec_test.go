package dotenv

import (
	stderrors "errors"
	"reflect"
	"strings"
	"testing"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

func TestEndecEncode(t *testing.T) {
	codec := Endec{}
	input := map[string]any{
		"APP_NAME": "Zenith",
		"GREETING": "hello world",
	}

	encoded, err := codec.Encode(input)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	want := "APP_NAME=\"Zenith\"\nGREETING=\"hello world\"\n"
	if string(encoded) != want {
		t.Fatalf("Encode() = %q, want %q", encoded, want)
	}
}

func TestEndecDecode(t *testing.T) {
	codec := Endec{}
	input := []byte("# comment\nAPP_NAME=\"Zenith\"\nexport GREETING=\"hello world\"\n")
	want := map[string]any{
		"APP_NAME": "Zenith",
		"GREETING": "hello world",
	}

	var got map[string]any
	if err := codec.Decode(input, &got); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if len(got) != len(want) {
		t.Fatalf("Decode() returned %d values, want %d", len(got), len(want))
	}
	for key, wantValue := range want {
		if got[key] != wantValue {
			t.Errorf("Decode()[%q] = %v, want %v", key, got[key], wantValue)
		}
	}
}

func TestEndecErrors(t *testing.T) {
	codec := Endec{}

	for _, input := range []map[string]any{
		{"bad-key": "value"},
		{"COUNT": 42},
	} {
		if _, err := codec.Encode(input); err == nil {
			t.Errorf("Encode(%#v) expected an error", input)
		} else {
			assertConfigError(t, err, zenitherrors.ErrEncode)
		}
	}

	for _, input := range [][]byte{
		[]byte("BROKEN"),
		[]byte("KEY=\"unterminated"),
	} {
		if err := codec.Decode(input, new(map[string]any)); err == nil {
			t.Errorf("Decode(%q) expected an error", input)
		} else {
			assertConfigError(t, err, zenitherrors.ErrDecode)
		}
	}

	if err := codec.Decode([]byte("KEY=value"), nil); err == nil {
		t.Error("Decode() expected an error for a nil destination")
	} else {
		assertConfigError(t, err, zenitherrors.ErrDecode)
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

func TestEndecRoundTrip(t *testing.T) {
	codec := Endec{}
	input := map[string]any{"MESSAGE": "line one\nline two"}

	encoded, err := codec.Encode(input)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	if !strings.Contains(string(encoded), `MESSAGE="line one\nline two"`) {
		t.Fatalf("Encode() did not quote newline value: %q", encoded)
	}

	var decoded map[string]any
	if err := codec.Decode(encoded, &decoded); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if decoded["MESSAGE"] != input["MESSAGE"] {
		t.Fatalf("round trip value = %q, want %q", decoded["MESSAGE"], input["MESSAGE"])
	}
}

func TestEndecRoundTripLongValues(t *testing.T) {
	input := map[string]any{
		"LONG":    strings.Repeat("x", 70*1024),
		"SPECIAL": "quote \" slash \\\n# text",
	}

	codec := Endec{}
	encoded, err := codec.Encode(input)
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	var decoded map[string]any
	if err := codec.Decode(encoded, &decoded); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if !reflect.DeepEqual(decoded, input) {
		t.Fatal("round-trip values differ from input")
	}
}

func TestEndecDecodeLiteralSyntax(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"KEY='value'", "'value'"},
		{"KEY=value # comment", "value # comment"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			var got map[string]any
			if err := (Endec{}).Decode([]byte(tt.input), &got); err != nil {
				t.Fatalf("Decode() error = %v", err)
			}
			if got["KEY"] != tt.want {
				t.Fatalf("Decode()[KEY] = %#v, want %q", got["KEY"], tt.want)
			}
		})
	}
}

func TestEndecDecodeQuotedValuePreservesCause(t *testing.T) {
	err := (Endec{}).Decode([]byte(`KEY="unterminated`), new(map[string]any))
	assertConfigError(t, err, zenitherrors.ErrDecode)
	var configErr *zenitherrors.ConfigError
	if !stderrors.As(err, &configErr) || configErr.Cause() == nil {
		t.Fatalf("Decode() error = %v, want preserved quote error", err)
	}
}

func FuzzEndecDecode(f *testing.F) {
	for _, input := range []string{
		"",
		"# comment\nAPP_NAME=Zenith\nexport PORT=8080",
		`MESSAGE="quote \" slash \\ newline \n"`,
		"EMPTY=\nLITERAL='value'\nINLINE=value # literal",
		"_KEY_1=value",
		"KEY=first\nKEY=last",
		"1INVALID=value",
		"INVALID-KEY=value",
		"BROKEN",
		`KEY="unterminated`,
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
		if !reflect.DeepEqual(decoded, roundTrip) {
			t.Fatalf("round trip changed values: %#v != %#v", decoded, roundTrip)
		}
	})
}
