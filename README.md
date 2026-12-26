![Zenith](docs/assets/zenith-title.svg)

Load configuration files into Go structs.

[![CI](https://github.com/maneeshaindrachapa/zenith/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/maneeshaindrachapa/zenith/actions/workflows/ci.yml)
[![License](https://img.shields.io/github/license/maneeshaindrachapa/zenith)](https://github.com/maneeshaindrachapa/zenith/blob/main/LICENSE)

Zenith is a Go library for reading JSON, YAML, TOML, and dotenv files.
It chooses a decoder, maps settings into exported struct fields, applies
defaults, and reports configuration errors. It is not a standalone settings
editor: applications decide which settings users can change.

[Quick start](#quick-start) |
[Load and Decode](#load-and-decode) |
[Environment overrides](#environment-overrides) |
[File formats](#file-formats) |
[Field mapping](#field-mapping) |
[Validation](#validation) |
[Error handling](#error-handling) |
[Codecs and registry](#codecs-and-registry) |
[Compatibility](#compatibility) |
[Contributing](#contributing)

## Quick start

Install from your application's Go module. The current repository requires
**Go 1.26.1 or newer**. This README describes the current main branch; consult the
README at your chosen release tag when pinning a version.

```sh
go get github.com/maneeshaindrachapa/zenith
```

### 1. Create config.json

```json
{
  "name": "Zenith",
  "port": 8080,
  "enabled": true,
  "timeout": "5s"
}
```

### 2. Create main.go

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/maneeshaindrachapa/zenith"
)

type Config struct {
	Name    string        `json:"name" required:"true"`
	Port    int           `json:"port" default:"8080"`
	Enabled bool          `json:"enabled"`
	Timeout time.Duration `json:"timeout" default:"5s"`
}

func main() {
	var cfg Config
	if err := zenith.Load("config.json", &cfg, zenith.WithStrictMapping()); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%s: port=%d enabled=%t timeout=%s\n",
		cfg.Name, cfg.Port, cfg.Enabled, cfg.Timeout)
}
```

### 3. Run the application

Keep both files in the application's working directory, then run:

```sh
go run .
```

Expected output:

```text
Zenith: port=8080 enabled=true timeout=5s
```

## Load and Decode

| Function | Use it when |
| --- | --- |
| `zenith.Load(path, &cfg, opts...)` | Settings are in a file. Its extension selects the decoder. |
| `zenith.Decode(data, format, &cfg, opts...)` | You already have the bytes and can name the format. |
| `zenith.LoadSources(sources, &cfg, opts...)` | Merge ordered files and/or byte payloads before mapping. |

All three functions require a non-nil pointer to a struct. They do not accept a map
as the target. The following snippets reuse `Config` from the quick start and
run inside your application.

```go
var cfg Config
if err := zenith.Decode(
	[]byte(`{"name":"Zenith","enabled":true}`),
	"json",
	&cfg,
	zenith.WithStrictMapping(),
); err != nil {
	log.Fatal(err)
}

fmt.Printf("%s: port=%d enabled=%t timeout=%s\n",
	cfg.Name, cfg.Port, cfg.Enabled, cfg.Timeout)
```

Missing `port` and `timeout` use their defaults.
`Load` resolves relative paths from the process's working directory, not from
the Go source file. A path without an extension returns `ErrMissingExtension`.

### Merge multiple sources

Use `FileSource` for a file and `BytesSource` for bytes with an explicit
format. Sources are applied in order: **later sources take precedence**.
For example, starting with the quick-start `config.json`:

```go
var cfg Config
sources := []zenith.Source{
	zenith.FileSource("config.json"),
	zenith.BytesSource([]byte("port = 9000\n"), "toml"),
}
if err := zenith.LoadSources(sources, &cfg, zenith.WithStrictMapping()); err != nil {
	log.Fatal(err)
}

fmt.Println(cfg.Name, cfg.Port) // Zenith 9000
```

- Nested objects merge recursively. Later scalar values, lists, and nulls
  replace earlier values; lists are not concatenated.
- Field names and supported tag aliases identify the same field, including
  case, underscore, and hyphen normalization. Ambiguous keys within one
  source are rejected with `ErrInvalidValue`.
- Sources are decoded and merged before mapping, so required fields may be
  supplied by different sources. Defaults, strict mapping, and `Validate()`
  apply once to the final result.
- An explicit empty string or null overrides the earlier source value; the
  usual empty/null mapping rules still apply. In particular, null leaves an
  existing target field unchanged.
- At least one source is required. File, format, and decode errors identify the
  one-based source number and preserve their underlying error categories.
  Decoding or merging errors leave the target untouched. As with `Load`,
  mapping or validation errors may partially update it.

### Environment overrides

Process environment overrides are **disabled by default**. Enable them for
`Load`, `Decode`, or `LoadSources` with a non-empty prefix:

```go
var cfg Config
if err := zenith.Load("config.json", &cfg, zenith.WithEnvPrefix("APP")); err != nil {
	log.Fatal(err)
}
```

With `APP_NAME=production` and `APP_PORT=9000`, the environment values take
precedence over the file. The prefix is matched exactly; `APP` and `APP_`
both select names beginning with `APP_`. Nested fields use a double
underscore: `APP_DATABASE__HOST` overrides `database.host`.

- Each name segment matches a field name or its `zenith`, `json`, `env`, or
  `mapstructure` alias, ignoring case, underscores, and hyphens. For example,
  a field tagged `env:"SERVICE_PORT"` can be overridden by `APP_SERVICE_PORT`.
- Unrecognized prefixed variables are ignored, including in strict mode.
  Multiple environment names matching the same field, or conflicting object
  and nested-field overrides, return `ErrInvalidValue`.
- Values are strings and use the normal field conversions. For slice fields,
  supply a JSON array, such as `APP_HOSTS='["one","two"]'`. Fields implementing
  `encoding.TextUnmarshaler` receive the original string.
- Overrides apply after all file and byte sources, but before defaults,
  required checks, and validation. Empty strings follow the usual mapping
  rules, including `WithPreserveExistingOnEmpty()`.
- An empty prefix is invalid. The environment is read at load time; Zenith does
  not modify it.

An `env` byte or file source is dotenv-formatted data, not a process
environment override.

## File formats

| Format | File extensions | Names for Decode |
| --- | --- | --- |
| JSON | `.json` | `json` |
| YAML | `.yaml`, `.yml` | `yaml`, `yml` |
| TOML | `.toml` | `toml` |
| dotenv | `.env`, `.dotenv` | `env`, `dotenv` |

Format names are case-insensitive; surrounding spaces and a leading dot are accepted.

### The same settings in YAML, TOML, and dotenv

#### config.yaml

```yaml
name: Zenith
port: 8080
enabled: true
timeout: 5s
```

#### config.toml

```toml
name = "Zenith"
port = 8080
enabled = true
timeout = "5s"
```

#### config.env

```sh
NAME=Zenith
PORT=8080
ENABLED=true
TIMEOUT=5s
```

Dotenv values are strings that the mapper converts to the target field types.
Reading a dotenv file does not itself read or modify the process environment.
Single quotes and inline `#` text in unquoted values are literal.
Double-quoted values must be complete Go-quoted strings, without trailing comments.

## Field mapping

- Only exported, settable struct fields are mapped.
- Field names and aliases from `zenith`, `json`, `env`, and `mapstructure` tags are recognized.
- Matching ignores case, underscores, and hyphens: `max_connections`, `max-connections`, and `MaxConnections` match.
- A `-` name in a recognized tag excludes the field from input mapping.
- Avoid multiple input keys that normalize to the same name.

Supported targets include strings, booleans, signed and unsigned integers,
floats, durations, slices, nested structs, pointers, and fields implementing
Go's `encoding.TextUnmarshaler`.

```go
type Database struct {
	Host string `json:"host" required:"true"`
	Port int    `json:"port" default:"5432"`
}

type ServiceConfig struct {
	Database Database `json:"database"`
	Hosts    []string `json:"hosts"`
	Ignored  string   `json:"-"`
}
```

Nested objects map to nested structs; arrays map to slices. String durations
such as `250ms` and `5s` use Go duration syntax. Numeric durations are
interpreted as nanoseconds.

### Defaults and empty values

| Input | Behavior |
| --- | --- |
| Missing key with a `default` tag | The default is converted and assigned. |
| Missing optional key without a default | The existing field value is unchanged. |
| Explicit `""` | Does not trigger a default; normally overwrites a string field. |
| `null` | Does not assign a new field value. Use application validation when null or zero values are unacceptable. |

To preserve existing values when an input contains an empty string:

```go
cfg := Config{Name: "existing", Port: 9000}
if err := zenith.Decode(
	[]byte(`{"name":"existing","port":""}`),
	"json",
	&cfg,
	zenith.WithPreserveExistingOnEmpty(),
); err != nil {
	log.Fatal(err)
}

fmt.Println(cfg.Port)
```

This prints `9000`. Missing required fields still fail, even when a target
already has values; include required input keys when loading.
Required empty strings are also rejected with the preserve option.

## Validation

Required fields can use `required:"true"`, `validate:"required"`, or
`zenith:",required"`. These checks reject missing fields and explicit empty
strings; they do not enforce numeric ranges or other application rules.

Add a `Validate() error` method to the target struct to check application rules
after mapping. For the quick-start `Config`:

```go
func (c *Config) Validate() error {
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535")
	}

	if c.Timeout <= 0 {
		return fmt.Errorf("timeout must be positive")
	}

	return nil
}
```

Return errors from validation rather than logging them inside the validator.
Zenith wraps them as `ErrValidation` and preserves the cause.
Use a fresh target when loading: a failed mapping or validation can leave
the target partially updated. Only publish the configuration after success.

### Reject unknown settings

Unknown keys are ignored by default. Add `zenith.WithStrictMapping()` to reject
them, including unknown keys inside nested structs. Errors identify a field
path such as `database.unknown`.

## Error handling

Use Go's `errors.Is` for categories and `errors.As` for structured details.
Add `"errors"` to your imports for this example:

```go
var cfg Config
err := zenith.Decode([]byte(`{"name":"Zenith","port":"invalid"}`), "json", &cfg)
if err != nil {
	var configErr *zenith.ConfigError
	if errors.As(err, &configErr) {
		fmt.Printf("kind=%v field=%s reason=%s\n",
			configErr.ErrorKind(), configErr.FieldPath(), configErr.ErrorReason())
	}

	if errors.Is(err, zenith.ErrInvalidValue) {
		fmt.Println("Check the type and value of the reported setting.")
	} else {
		log.Fatal(err)
	}
}
```

| Error category | Meaning |
| --- | --- |
| `ErrMissingExtension`, `ErrUnsupportedFormat` | No file extension or no registered codec. |
| `ErrReadFile` | The file could not be read. |
| `ErrDecode`, `ErrEncode` | Parsing or serialization failed. |
| `ErrInvalidTarget`, `ErrInvalidValue` | An invalid target or a failed field conversion. |
| `ErrUnknownField`, `ErrRequiredField` | A strict-mapping or required-field check failed. |
| `ErrValidation` | The target's Validate method returned an error. |
| `ErrRegistry` | Invalid codec registration, such as an empty format or a nil codec. |

`ConfigError` exposes `ErrorKind()`, `FieldPath()`, `FormatName()`,
`ErrorReason()`, and `Cause()`. Not every error populates every detail.
The corresponding public interfaces are `Kinded`, `FieldPathed`, `Formatted`,
`Reasoned`, and `Caused`.

## Codecs and registry

### Work directly with maps

The public `encoding` package provides lower-level decoders and encoders.
Add this import alongside the quick-start imports:

```go
import zenithencoding "github.com/maneeshaindrachapa/zenith/encoding"
```

```go
decoder, err := zenithencoding.DecoderFor("yaml")
if err != nil {
	log.Fatal(err)
}

var values map[string]any
if err := decoder.Decode([]byte("name: Zenith\nport: 8080"), &values); err != nil {
	log.Fatal(err)
}

encoder, err := zenithencoding.EncoderFor("json")
if err != nil {
	log.Fatal(err)
}

data, err := encoder.Encode(values)
if err != nil {
	log.Fatal(err)
}

fmt.Println(string(data))
```

Pass a non-nil map pointer to a decoder. Encoding support depends on the format;
for example, dotenv accepts valid environment-style keys and string values only.

### Register a format

Implement `encoding.Codec` for a new parser and register it before loading.
A codec has these methods:

```go
type Codec interface {
	Encode(map[string]any) ([]byte, error)
	Decode([]byte, *map[string]any) error
}
```

To reuse an existing codec under a new format name:

```go
codec, err := zenithencoding.CodecFor("json")
if err != nil {
	log.Fatal(err)
}

if err := zenithencoding.Register("app", codec); err != nil {
	log.Fatal(err)
}

var cfg Config
if err := zenith.Decode([]byte(`{"name":"Zenith"}`), "app", &cfg); err != nil {
	log.Fatal(err)
}

fmt.Println(cfg.Name)
```

Files ending in `.app` can now use `zenith.Load`.
`RegisteredFormats()` returns a sorted snapshot of registered names.
Registering an existing name replaces its codec. All `Registry` values share
the same registry; they are not isolated instances.

Registration, lookup, and format enumeration are safe for concurrent use.
Custom codecs must synchronize their own mutable state. Do not concurrently
load into the same target struct without application-level synchronization.

## Compatibility

- **Minimum Go:** 1.26.1, declared in [go.mod](go.mod).
- **CI matrix:** Linux, macOS, and Windows with the minimum Go version from go.mod and the latest stable Go release.
- **Before 1.0:** minor releases may change the public API; patch releases are intended for compatible fixes.
- **From 1.0:** semantic versioning requires a major release for breaking public API changes, a minor release for compatible features, and a patch release for compatible fixes.

Pin a released version in your application's go.mod and review release notes
before upgrading. Zenith does not provide file watching or automatic reloads.

## Contributing

After cloning, enable the local commit-message hook once:

```sh
make setup-hooks
```

Use Conventional Commits such as `feat: add config loader` or
`fix(mapper): reject invalid values`. Scopes are optional; ticket IDs are not
required. Use `!` before the colon for breaking changes. Git-generated merge,
revert, and autosquash messages are accepted.

| Command | Purpose |
| --- | --- |
| `make test` | Run all Go tests, including fuzz seeds. |
| `make test-unit` | Run the same full Go test suite as `make test`; it also includes regression and smoke tests. |
| `make test-regression` | Run tests named `TestRegression...` across all packages, without using cached results; fail if none exist. |
| `make test-smoke` | Run tests named `TestSmoke...` across all packages, without using cached results; fail if none exist. |
| `make test-race` | Run all Go tests with the race detector, without using cached results. |
| `make benchmark` | Run benchmarks five times, reporting time and allocations. |
| `make test-hooks` | Check the commit-message hook. |
| `go test -race ./...` | Detect data races, including concurrent registry access. |
| `go vet ./...` | Run Go static analysis. |
| `golangci-lint run --timeout=5m ./...` | Run Go lint checks across all packages. |
| `go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` | Check reachable vulnerabilities with the current stable Go release. |
| `go mod verify` | Verify downloaded dependencies against their checksums. |
| `go mod tidy -diff` | Fail if go.mod or go.sum needs tidying, without modifying either file. |
| `make coverage` | Generate coverage.out and fail below 90% exact statement coverage. |
| `make fuzz` | Fuzz each of the four parsers for 10 seconds with two workers. |
| `make fuzz FUZZ_TIME=1m` | Run a longer local fuzz campaign. |

Benchmarks cover flat JSON, YAML, TOML, and dotenv decoding and file loading;
larger nested JSON, YAML, and TOML decoding; and concurrent codec lookup.
Run `make benchmark BENCH_TIME=100ms BENCH_COUNT=1` for a quick check.
Compare repeated results with `benchstat` on the same machine and Go version.
Run benchmarks without the race detector; race tests are a separate check.

The [CI workflow](.github/workflows/ci.yml) runs on every pull request, push to
`main`, and Monday at 00:00 UTC. It can also be started manually.

- Unit tests, `go vet`, and race tests run on Linux, macOS, and Windows with
  both the minimum Go version from `go.mod` and the latest stable Go release.
  Windows race tests use a GCC compiler installed through MSYS2.
- Formatting, commit-message hook tests, parser fuzzing, and the exact 90%
  statement-coverage gate run on Linux with the minimum Go version.
- Independent jobs run golangci-lint, `govulncheck`, and dependency integrity
  checks. The vulnerability scan uses the current stable Go release.
- All actions are pinned to full commit SHAs, checkout does not persist
  credentials, and workflow permissions are limited to `contents: read`.
- [Dependabot](.github/dependabot.yml) opens weekly update PRs for Go modules
  and GitHub Actions. Pinned golangci-lint and govulncheck tool versions are
  maintained separately.

For matching local lint results, install golangci-lint **v2.16.0** using the
[official installation instructions](https://golangci-lint.run/docs/welcome/install/local/).
The lint job pins this version and uses the Go version declared in `go.mod`.

### Project layout

Zenith uses a lightweight hexagonal architecture: the configuration-loading
use case depends on ports, not on filesystem or parser implementations.
The public Go APIs are the entry points, and adapters implement the ports.

```text
zenith/
|-- zenith.go                    # Public API and dependency wiring
|-- zenith_test.go               # Public API tests
|-- encoding/                   # Public codec API and shared registry
|-- internal/
|   |-- application/
|   |   `-- config/              # Load and Decode use case
|   |-- domain/
|   |   `-- errors/              # Configuration error types and categories
|   |-- ports/                   # Interfaces used by the application
|   |   |-- codec.go
|   |   |-- decoder_registry.go
|   |   |-- file_reader.go
|   |   `-- mapper.go
|   `-- adapters/
|       |-- codec/               # JSON, YAML, TOML, and dotenv parsers
|       |   |-- json/
|       |   |-- yaml/
|       |   |-- toml/
|       |   `-- dotenv/
|       |-- filesystem/          # OS-backed FileReader
|       `-- mapper/              # Reflection-based struct mapping
|-- docs/assets/                 # README images
|-- scripts/                     # Developer tooling and hook tests
|-- .githooks/                   # Executable Git hooks
|-- .github/workflows/           # CI configuration
|-- go.mod
|-- go.sum
|-- Makefile
|-- README.md
`-- LICENSE
```

Tests live beside the Go packages they exercise.
README images belong in [docs/assets](docs/assets); developer tooling belongs
in [scripts](scripts); executable Git hooks belong in [.githooks](.githooks);
CI configuration belongs in [.github/workflows](.github/workflows).

| Layer | Responsibility | Dependencies |
| --- | --- | --- |
| [domain/errors](internal/domain/errors) | Shared error types, categories, and causes. | Go standard library only. |
| [ports](internal/ports) | Contracts for reading, decoding, registry lookup, and mapping. | Go standard library only. |
| [application/config](internal/application/config) | Coordinates loading and decoding through injected ports. | Ports, domain errors, and the Go standard library. |
| [adapters](internal/adapters) | Implements filesystem access, format parsing, and struct mapping. | Domain errors, the Go standard library, and parser libraries where needed. |
| [zenith.go](zenith.go) and [encoding](encoding) | Public entry points and composition: construct and connect implementations. | Application, ports, domain errors, and adapters. |

The application layer must not import adapters or the public entry points.
Adapters must not import the application layer. Add a new integration by
implementing an existing port, or define a small port when the use case needs
a new capability. Wire implementations at the public entry points rather than
inside the use case.

This is a library, so it does not need a `cmd/` executable or empty controller,
repository, and service directories. Public import paths remain
`github.com/maneeshaindrachapa/zenith` and
`github.com/maneeshaindrachapa/zenith/encoding`.
