package repository

import (
	"os"
	"picture_image_converter/internal/core"
)

// fileRepo implements core.FileRepository
type fileRepo struct{}

// NewFileRepo creates a new file repository instance
func NewFileRepo() core.FileRepository {
	return &fileRepo{}
}

// WriteFile saves data to the specified path with default permissions
func (r *fileRepo) WriteFile(path string, data []byte) error {
	return os.WriteFile(path, data, 0644)
}
