package ports

// Encoder converts configuration data into a format-specific byte payload.
type Encoder interface {
	Encode(map[string]any) ([]byte, error)
}

// Decoder parses a format-specific byte payload into configuration data.
type Decoder interface {
	Decode([]byte, *map[string]any) error
}

// Codec combines encoding and decoding for a single data format.
type Codec interface {
	Encoder
	Decoder
}
