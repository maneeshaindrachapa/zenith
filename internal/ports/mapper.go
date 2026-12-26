package ports

// Mapper copies decoded configuration values into an application struct.
type Mapper interface {
	// MapToStruct maps one decoded source into the target.
	MapToStruct(map[string]any, any) error
	// MapSourcesToStruct merges ordered decoded sources before mapping the target.
	MapSourcesToStruct([]map[string]any, any) error
}
