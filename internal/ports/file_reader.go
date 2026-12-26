package ports

// FileReader reads configuration bytes from a path.
type FileReader interface {
	ReadFile(path string) ([]byte, error)
}
