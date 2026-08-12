package image_converter

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
)

// encodeJPEG encodes the image as JPEG with the given quality (0–100)
func encodeJPEG(img image.Image, quality int) ([]byte, error) {
	buf := new(bytes.Buffer)

	err := jpeg.Encode(
		buf,
		img,
		&jpeg.Options{Quality: quality},
	)

	return buf.Bytes(), err
}

// encodePNG encodes the image as PNG (lossless compression)
func encodePNG(img image.Image) ([]byte, error) {
	buf := new(bytes.Buffer)

	err := png.Encode(
		buf,
		img,
	)

	return buf.Bytes(), err
}
