package config

import (
	stderrors "errors"
	"fmt"
	"path/filepath"

	zenitherrors "github.com/maneeshaindrachapa/zenith/internal/domain/errors"
	"github.com/maneeshaindrachapa/zenith/internal/ports"
)

// Loader coordinates reading, decoding, and mapping configuration.
type Loader struct {
	files    ports.FileReader
	decoders ports.DecoderRegistry
	mapper   ports.Mapper
}

// NewLoader creates a configuration loader from its required ports.
func NewLoader(files ports.FileReader, decoders ports.DecoderRegistry, mapper ports.Mapper) Loader {
	return Loader{
		files:    files,
		decoders: decoders,
		mapper:   mapper,
	}
}

// Load reads path, decodes it using the file extension, and maps values into target.
func (l Loader) Load(path string, target any) error {
	format := filepath.Ext(path)
	if format == "" {
		return &zenitherrors.ConfigError{Kind: zenitherrors.ErrMissingExtension, Operation: "load config", Path: path, Reason: "file extension is required"}
	}

	data, err := l.files.ReadFile(path)
	if err != nil {
		if isConfigError(err) {
			return err
		}
		return &zenitherrors.ConfigError{Kind: zenitherrors.ErrReadFile, Operation: "load config", Path: path, CauseErr: err}
	}

	if err := l.Decode(data, format, target); err != nil {
		if isConfigError(err) {
			return err
		}
		return &zenitherrors.ConfigError{Kind: zenitherrors.ErrDecode, Operation: "load config", Path: path, Format: format, CauseErr: err}
	}
	return nil
}

// Decode decodes data with the registered decoder for format and maps it into target.
func (l Loader) Decode(data []byte, format string, target any) error {
	values, err := l.decodeValues(data, format)
	if err != nil {
		return err
	}

	if err := l.mapper.MapToStruct(values, target); err != nil {
		if isConfigError(err) {
			return err
		}
		return &zenitherrors.ConfigError{Kind: zenitherrors.ErrDecode, Operation: "map config", Format: format, CauseErr: err}
	}
	return nil
}

// decodeValues selects a decoder and returns its decoded configuration values.
func (l Loader) decodeValues(data []byte, format string) (map[string]any, error) {
	decoder, err := l.decoders.DecoderFor(format)
	if err != nil {
		if isConfigError(err) {
			return nil, err
		}
		return nil, &zenitherrors.ConfigError{Kind: zenitherrors.ErrDecode, Operation: "find decoder", Format: format, CauseErr: err}
	}

	values := make(map[string]any)
	if err := decoder.Decode(data, &values); err != nil {
		if isConfigError(err) {
			return nil, err
		}
		return nil, &zenitherrors.ConfigError{Kind: zenitherrors.ErrDecode, Operation: "decode config", Format: format, CauseErr: err}
	}
	return values, nil
}

// Source describes an input file or a byte payload for LoadSources.
type Source struct {
	Path   string
	Data   []byte
	Format string
	File   bool
	Valid  bool
}

// LoadSources decodes each source before merging and mapping the result once.
func (l Loader) LoadSources(sources []Source, target any) error {
	if len(sources) == 0 {
		return zenitherrors.NewInvalidValue("", "at least one source is required")
	}
	values := make([]map[string]any, 0, len(sources))
	for i, source := range sources {
		if !source.Valid {
			return fmt.Errorf("source %d: %w", i+1, zenitherrors.NewInvalidValue("", "invalid source"))
		}
		data, format := source.Data, source.Format
		if source.File {
			format = filepath.Ext(source.Path)
			if format == "" {
				err := &zenitherrors.ConfigError{Kind: zenitherrors.ErrMissingExtension, Operation: "load config", Path: source.Path, Reason: "file extension is required"}
				return fmt.Errorf("source %d: %w", i+1, err)
			}
			var err error
			data, err = l.files.ReadFile(source.Path)
			if err != nil {
				if !isConfigError(err) {
					err = &zenitherrors.ConfigError{Kind: zenitherrors.ErrReadFile, Operation: "load config", Path: source.Path, CauseErr: err}
				}
				return fmt.Errorf("source %d: %w", i+1, err)
			}
		}
		decoded, err := l.decodeValues(data, format)
		if err != nil {
			return fmt.Errorf("source %d: %w", i+1, err)
		}
		values = append(values, decoded)
	}
	if err := l.mapper.MapSourcesToStruct(values, target); err != nil {
		if isConfigError(err) {
			return err
		}
		return &zenitherrors.ConfigError{Kind: zenitherrors.ErrDecode, Operation: "map config", CauseErr: err}
	}
	return nil
}

// isConfigError reports whether err wraps a structured configuration error.
func isConfigError(err error) bool {
	var configErr *zenitherrors.ConfigError
	return stderrors.As(err, &configErr)
}
