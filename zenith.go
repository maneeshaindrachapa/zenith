package zenith

import (
	"github.com/maneeshaindrachapa/zenith/encoding"
	"github.com/maneeshaindrachapa/zenith/internal/adapters/filesystem"
	"github.com/maneeshaindrachapa/zenith/internal/adapters/mapper"
	"github.com/maneeshaindrachapa/zenith/internal/application/config"
	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
)

var (
	// ErrUnknownField reports decoded data that does not map to a struct field.
	ErrUnknownField = zenitherrors.ErrUnknownField

	// ErrRequiredField reports a required struct field with no usable value.
	ErrRequiredField = zenitherrors.ErrRequiredField

	// ErrUnsupportedFormat reports that no codec is registered for a format.
	ErrUnsupportedFormat = zenitherrors.ErrUnsupportedFormat

	// ErrMissingExtension reports a config file path with no extension.
	ErrMissingExtension = zenitherrors.ErrMissingExtension

	// ErrReadFile reports a file read failure.
	ErrReadFile = zenitherrors.ErrReadFile

	// ErrEncode reports an encoding failure.
	ErrEncode = zenitherrors.ErrEncode

	// ErrDecode reports a decoding failure.
	ErrDecode = zenitherrors.ErrDecode

	// ErrInvalidTarget reports an invalid mapping target.
	ErrInvalidTarget = zenitherrors.ErrInvalidTarget

	// ErrInvalidValue reports an invalid or unsupported config value.
	ErrInvalidValue = zenitherrors.ErrInvalidValue

	// ErrValidation reports a user validation failure.
	ErrValidation = zenitherrors.ErrValidation

	// ErrRegistry reports invalid codec registry usage.
	ErrRegistry = zenitherrors.ErrRegistry
)

// ConfigError is the single structured error type used by Zenith.
type ConfigError = zenitherrors.ConfigError

// Kinded exposes the sentinel error kind wrapped by ConfigError.
type Kinded = zenitherrors.Kinded

// FieldPathed exposes the config field path related to an error.
type FieldPathed = zenitherrors.FieldPathed

// Formatted exposes the config format related to an error.
type Formatted = zenitherrors.Formatted

// Reasoned exposes a short reason related to an error.
type Reasoned = zenitherrors.Reasoned

// Caused exposes the lower-level error wrapped by ConfigError.
type Caused = zenitherrors.Caused

// Option customizes how configuration values are loaded and mapped.
type Option func(*options)

type options struct {
	mapper mapper.Options
}

// Source is a configuration input created by FileSource or BytesSource.
type Source struct {
	source config.Source
}

// FileSource describes a configuration file whose extension selects its codec.
func FileSource(path string) Source {
	return Source{source: config.Source{Path: path, File: true, Valid: true}}
}

// BytesSource describes configuration data to decode using the named format.
func BytesSource(data []byte, format string) Source {
	return Source{source: config.Source{Data: data, Format: format, Valid: true}}
}

// LoadSources decodes and merges ordered sources, then maps and validates once.
// Later sources override earlier sources.
func LoadSources(sources []Source, target any, opts ...Option) error {
	inputs := make([]config.Source, len(sources))
	for i, source := range sources {
		inputs[i] = source.source
	}
	return defaultLoader(opts...).LoadSources(inputs, target)
}

// Load reads path, decodes it using the file extension, and maps values into target.
func Load(path string, target any, opts ...Option) error {
	return defaultLoader(opts...).Load(path, target)
}

// Decode decodes data with the registered decoder for format and maps it into target.
func Decode(data []byte, format string, target any, opts ...Option) error {
	return defaultLoader(opts...).Decode(data, format, target)
}

// WithStrictMapping returns an error when decoded data contains unknown fields.
func WithStrictMapping() Option {
	return func(opts *options) {
		opts.mapper.Strict = true
	}
}

// WithPreserveExistingOnEmpty keeps existing struct values when config contains "".
func WithPreserveExistingOnEmpty() Option {
	return func(opts *options) {
		opts.mapper.PreserveExistingOnEmpty = true
	}
}

// WithEnvPrefix enables process-environment overrides for the given prefix.
// An underscore is appended if absent; nested fields use double underscores.
func WithEnvPrefix(prefix string) Option {
	return func(opts *options) {
		opts.mapper.Environment = true
		opts.mapper.EnvironmentPrefix = prefix
	}
}

// defaultLoader builds a loader with the standard adapters and mapping options.
func defaultLoader(opts ...Option) config.Loader {
	settings := options{}
	for _, opt := range opts {
		if opt != nil {
			opt(&settings)
		}
	}

	return config.NewLoader(filesystem.OS{}, encoding.DefaultRegistry(), mapper.Reflect{Options: settings.mapper})
}
