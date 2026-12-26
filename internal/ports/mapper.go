package ports

// Mapper copies decoded configuration values into an application struct.
type Mapper interface {
	MapToStruct(map[string]any, any) error
}
