# Zenith

<a href="https://github.com/maneeshaindrachapa/zenith/actions/workflows/test-coverage.yml"><img src="https://github.com/maneeshaindrachapa/zenith/actions/workflows/test-coverage.yml/badge.svg" alt="test-coverage" /></a>
<a href="https://github.com/maneeshaindrachapa/zenith/blob/main/LICENSE"><img src="https://img.shields.io/github/license/maneeshaindrachapa/zenith" alt="License" /></a>

Zenith helps Go applications read settings from a file instead of keeping them
inside the application code. For example, a settings file can hold a server's
port number or timeout.

For non-developers: you edit the settings file; the application uses Zenith to
read it. Zenith is a developer library, not a standalone app or settings editor.
The application decides which settings are available.

## Supported file formats

| Format | File extensions |
| --- | --- |
| JSON | `.json` |
| YAML | `.yaml`, `.yml` |
| TOML | `.toml` |
| dotenv | `.env`, `.dotenv` |

## Compatibility and versioning

- **Minimum Go version:** Go 1.26.1, as declared in `go.mod`.
- **CI coverage:** tests and race checks run on Linux using the Go version in
  `go.mod`. Newer Go versions and other operating systems are not currently
  covered by a CI test matrix.
- **Before version 1.0:** breaking public API changes may happen in minor releases
  (for example, `0.1.x` to `0.2.0`). Patch releases are intended for compatible
  fixes.
- **From version 1.0:** the versioning policy follows semantic versioning:
  patches fix bugs, minor releases add compatible features, and breaking public
  API changes require a new major version.

For production applications, pin a released version in your project's `go.mod`
and review release notes before upgrading.

## Developer quick start

### Install

```sh
go get github.com/maneeshaindrachapa/zenith
```

### Load a settings file

Create `config.json`:

```json
{
  "name": "Zenith",
  "port": 8080,
  "enabled": true,
  "timeout": "5s"
}
```

Load it into a struct:

```go
package main

import (
	"log"
	"time"

	"github.com/maneeshaindrachapa/zenith"
)

type Config struct {
	Name    string        `json:"name"`
	Port    int           `json:"port"`
	Enabled bool          `json:"enabled"`
	Timeout time.Duration `json:"timeout"`
}

func main() {
	var cfg Config
	if err := zenith.Load("config.json", &cfg); err != nil {
		log.Fatal(err)
	}

	log.Printf("%+v", cfg)
}
```

`Load` reads a file and chooses a decoder from its extension. Use `Decode` when
you already have the bytes and know the format:

```go
var decoded Config
err := zenith.Decode([]byte(`{"name":"Zenith"}`), "json", &decoded)
```

Both functions map into a non-nil pointer to a struct; they do not accept
`map[string]any` as a target. To access decoded values directly, use
`encoding.DecoderFor` and decode into a `map[string]any`.

## Developer reference

<details>
<summary>Field mapping, validation, errors, and custom formats</summary>

### Input formats

When using `Decode`, format names are `json`, `yaml` (or `yml`), `toml`, and
`dotenv` (or `env`).

Dotenv values may be unquoted or double-quoted. Single quotes and inline `#`
text in unquoted values are literal. A double-quoted value must be a complete
Go-quoted string without a trailing comment.

### Field mapping and validation

Zenith maps decoded values into exported struct fields. It recognizes the
`zenith`, `json`, `env`, and `mapstructure` tags. Field names are matched
case-insensitively after `_` and `-` are removed, so `max_connections`,
`max-connections`, and `MaxConnections` can match the same field. A `-` tag
excludes a field.

Supported values include strings, booleans, signed and unsigned integers,
floats, `time.Duration`, slices, nested structs, pointers, and fields that
implement `encoding.TextUnmarshaler`. Values are checked before assignment;
for example, fractional numbers are not truncated into integers and negative
numbers are rejected for unsigned fields.

Defaults and required values can be declared on fields:

```go
type Config struct {
	Name string `json:"name" required:"true"`
	Port int    `json:"port" default:"8080"`
	Mode string `json:"mode" validate:"required"`
}
```

Required values can use `required:"true"`, `validate:"required"`, or
`zenith:",required"`. Defaults apply only when a value is missing, not when it
is explicitly empty. Implement `Validate() error` on the target struct for
application-specific validation.

Use strict mapping to reject configuration keys that do not match a struct
field:

```go
var cfg Config
err := zenith.Load("config.json", &cfg, zenith.WithStrictMapping())
```

By default, an explicit empty string overwrites the existing struct value.
Use `zenith.WithPreserveExistingOnEmpty()` to keep the existing value instead.

### Errors

Zenith wraps package-originated errors in `ConfigError` and preserves lower
level causes. Use `errors.Is` with the exported sentinels to handle common
failure categories:

- `ErrUnsupportedFormat`, `ErrMissingExtension`
- `ErrReadFile`, `ErrEncode`, `ErrDecode`
- `ErrInvalidTarget`, `ErrInvalidValue`, `ErrValidation`
- `ErrUnknownField`, `ErrRequiredField`, `ErrRegistry`

`ConfigError` also exposes error kind, field path, format, reason, and cause
through the `Kinded`, `FieldPathed`, `Formatted`, `Reasoned`, and `Caused`
interfaces.

### Custom codecs

A codec implements `Encode` and `Decode`:

```go
type Codec interface {
	Encode(map[string]any) ([]byte, error)
	Decode([]byte, *map[string]any) error
}
```

Register it with the public encoding package:

```go
import "github.com/maneeshaindrachapa/zenith/encoding"

err := encoding.Register("custom", MyCodec{})
```

The registered format can then be used with `zenith.Load` or `zenith.Decode`.

Codec registration, lookup, and format enumeration are safe for concurrent use.
Custom codecs must provide their own synchronization if their `Encode` or
`Decode` methods access shared mutable state.

</details>

## Contributing

Enable the local commit-message hook once per clone:

```sh
make setup-hooks
```

Use Conventional Commits such as `feat: add config loader` or
`fix(mapper): reject invalid values`. Scopes are optional; ticket IDs are not
required. Use `!` before the colon for breaking changes. Git-generated merge,
revert, and autosquash messages are also accepted. No commit template is needed.

Loading follows four steps: read the file, choose a decoder from its extension,
decode the settings, and copy them into the Go struct. File reading, decoding,
and field mapping have separate implementations.

Run the tests and race checks:

```sh
make test
make test-hooks
go test -race ./...
make coverage
make fuzz
```

`make coverage` fails below 90% repository-wide statement coverage, using exact
counts rather than rounded percentages. Fuzz seeds also run with the normal test
suite. `make fuzz` fuzzes JSON, YAML, TOML, and dotenv for 10 seconds each with
two workers per format. For a longer local run, use `make fuzz FUZZ_TIME=1m`.

## License

Zenith is licensed under the [MIT License](LICENSE).
