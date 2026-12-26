package ports

// DecoderRegistry finds a decoder for a named format.
type DecoderRegistry interface {
	DecoderFor(format string) (Decoder, error)
}
