package core

// ImageConverter defines the contract for the conversion service
type ImageConverter interface {
	Convert(srcPath string, opts ConvertOptions) (*ConvertResult, error)
}

// FileRepository defines the contract for file operations
type FileRepository interface {
	WriteFile(path string, data []byte) error
}
