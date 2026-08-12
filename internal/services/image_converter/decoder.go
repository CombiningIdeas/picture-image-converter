package image_converter

import (
	"image"
	"os"
	"picture_image_converter/internal/utils/errors"

	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

// decodeImage opens the image file as a stream from disk and decodes it
// without loading the entire file into memory. It supports JPEG, PNG, GIF,
// BMP, TIFF, WebP. Other formats (including SVG) return ErrInvalidFormat.
func decodeImage(path string) (image.Image, error) {
	// Open the file as a stream (io.Reader) – memory usage is minimal
	file, err := os.Open(path)
	if err != nil {
		return nil, errors.ErrReadFile
	}

	// Ensure the file is closed after the function returns to avoid leaking OS file descriptors
	defer file.Close()

	// image.Decode reads from the file stream in small chunks (buffered) directly from disk
	img, _, err := image.Decode(file)
	if err != nil {
		// Any decoding failure indicates an unsupported or corrupted file
		return nil, errors.ErrInvalidFormat
	}

	return img, nil
}
