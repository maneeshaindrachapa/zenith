# Zenith

Zenith is a Go configuration loader. It selects a decoder from a file's
extension, decodes the configuration, and maps its values into a struct.

## Installation

```sh
go get github.com/maneeshaindrachapa/zenith
```

## Quick start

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

## Supported formats

The default registry supports JSON (`json`), dotenv (`dotenv`, `env`), YAML
(`yaml`, `yml`), and TOML (`toml`). Zenith uses standards-compliant YAML and
TOML libraries.

Dotenv values may be unquoted or double-quoted. Single quotes and inline `#`
text in unquoted values are literal. A double-quoted value must be a complete
Go-quoted string without a trailing comment.

## Struct mapping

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

## Errors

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

## Custom codecs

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

## Architecture

Zenith keeps the loading use case independent of file access, decoding, and
struct mapping. `zenith.go` is the composition root: it wires the loader to the
default file reader, decoder registry, and mapper. The loader depends on ports;
adapters provide their implementations.

```mermaid
flowchart LR
    Caller["Application"]

    subgraph Public["Public packages and composition"]
        API["zenith.Load / zenith.Decode<br/>zenith.go"]
        Registry["encoding.Registry<br/>public registry facade"]
    end

    subgraph Core["Application core"]
        Loader["config.Loader<br/>internal/app/config"]
        subgraph Ports["Ports · internal/ports"]
            FilePort["FileReader"]
            DecoderPort["DecoderRegistry"]
            MapperPort["Mapper"]
        end
    end

    subgraph Adapters["Implementations"]
        FileReader["filereader.OS"]
        Mapper["mapper.Reflect"]
        subgraph Codecs["Format codecs · internal/adapters/codec"]
            JSON["JSON"]
            Dotenv["dotenv"]
            YAML["YAML"]
            TOML["TOML"]
        end
    end

    Caller --> API
    API --> Loader
    API -. "wires defaults" .-> FileReader
    API -. "wires defaults" .-> Registry
    API -. "wires defaults" .-> Mapper
    Loader --> FilePort
    Loader --> DecoderPort
    Loader --> MapperPort
    FileReader -. "implements" .-> FilePort
    Registry -. "implements" .-> DecoderPort
    Mapper -. "implements" .-> MapperPort
    Registry --> JSON
    Registry --> Dotenv
    Registry --> YAML
    Registry --> TOML
```

When `Load` runs, the loader reads the file, resolves a decoder from the
extension, decodes the bytes, and maps the resulting values into the target:

```mermaid
sequenceDiagram
    participant Caller
    participant API as zenith.Load
    participant Loader as config.Loader
    participant Reader as FileReader
    participant Registry as DecoderRegistry
    participant Decoder
    participant Mapper

    Caller->>API: Load(path, &cfg)
    API->>Loader: Load(path, target)
    Loader->>Loader: format = filepath.Ext(path)
    Loader->>Reader: ReadFile(path)
    Reader-->>Loader: bytes
    Loader->>Registry: DecoderFor(format)
    Registry-->>Loader: decoder
    Loader->>Decoder: Decode(bytes, &values)
    Decoder-->>Loader: decoded values
    Loader->>Mapper: MapToStruct(values, target)
    Mapper-->>Loader: result
    Loader-->>API: result
    API-->>Caller: result
```

## Development

Run the test suite:

```sh
make test
```
