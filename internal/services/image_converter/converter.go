package image_converter

import (
	"os"
	"path/filepath"
	"picture_image_converter/internal/core"
	"picture_image_converter/internal/utils/errors"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
)

// converter implements the image conversion logic
type converter struct {
	repo core.FileRepository
}

// NewConverter creates a new image converter service
func NewConverter(repo core.FileRepository) core.ImageConverter {
	return &converter{repo: repo}
}

// Convert processes the image according to the provided options and saves the result
func (c *converter) Convert(srcPath string, opts core.ConvertOptions) (*core.ConvertResult, error) {
	// Set default step if not provided
	if opts.Step <= 0 {
		opts.Step = 2
	}

	// PNG ignores target size, min quality and step – zero them out
	if opts.OutputFormat == FormatPNG {
		opts.TargetSize = 0
		opts.MinQuality = 0
		opts.Step = 0
	}

	// Decode the source image
	img, err := decodeImage(srcPath)
	if err != nil {
		return nil, err
	}

	// Resize if constraints are set
	if opts.MaxWidth > 0 || opts.MaxHeight > 0 {
		img = resizeImage(img, opts.MaxWidth, opts.MaxHeight)
	}

	var data []byte
	var quality int

	switch opts.OutputFormat {
	case FormatPNG:
		// Encode as PNG (lossless)
		data, err = encodePNG(img)
		if err != nil {
			return nil, err
		}

		quality = 0
		// PNG target size check is removed as it's always zeroed

	case FormatJPEG:
		// No target size limit: encode with the given quality
		if opts.TargetSize == 0 {
			data, err = encodeJPEG(img, opts.MinQuality)
			if err != nil {
				return nil, err
			}

			quality = opts.MinQuality

			break
		}

		// Generate a list of qualities from 100 down to MinQuality with Step
		qualities := []int{}
		for q := 100; q >= opts.MinQuality; q -= opts.Step {
			qualities = append(qualities, q)
		}

		// Ensure MinQuality is included
		if len(qualities) > 0 && qualities[len(qualities)-1] != opts.MinQuality {
			qualities = append(qualities, opts.MinQuality)
		}

		// Sort ascending for binary search
		for i, j := 0, len(qualities)-1; i < j; i, j = i+1, j-1 {
			qualities[i], qualities[j] = qualities[j], qualities[i]
		}

		// Binary search for the highest quality that fits within TargetSize
		low, high := 0, len(qualities)-1
		bestQuality := -1
		var bestData []byte

		for low <= high {
			mid := (low + high) / 2
			q := qualities[mid]
			d, e := encodeJPEG(img, q)
			if e != nil {
				// On error, try lower quality
				high = mid - 1
				continue
			}
			size := int64(len(d))
			if size <= opts.TargetSize {
				// Fits: remember and try higher quality
				bestQuality = q
				bestData = d
				low = mid + 1
			} else {
				// Too large: try lower quality
				high = mid - 1
			}
		}

		// If even minimum quality exceeds the target, report error
		if bestQuality == -1 {
			return nil, errors.ErrFileTooLarge
		}

		data = bestData
		quality = bestQuality
	}

	// Prepare output directory
	srcDir := filepath.Dir(srcPath)
	outputDir := filepath.Join(srcDir, "images_processed_by_the_PIC_program")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, errors.ErrWriteFile
	}

	// Build output filename
	base := filepath.Base(srcPath)
	oldExt := filepath.Ext(base)
	name := strings.TrimSuffix(base, oldExt)
	ext := "." + opts.OutputFormat
	var outName string

	if opts.OutputFormat == "jpeg" || opts.OutputFormat == "jpg" {
		finalW, finalH := img.Bounds().Dx(), img.Bounds().Dy()
		outName = name + "_conv_" + strconv.Itoa(finalW) + "x" + strconv.Itoa(finalH) + "_q" + strconv.Itoa(quality) + ext
	} else {
		outName = name + "_conv" + ext
	}

	outPath := filepath.Join(outputDir, outName)

	// Write the result
	if err := c.repo.WriteFile(outPath, data); err != nil {
		return nil, errors.ErrWriteFile
	}

	finalSize := int64(len(data))

	// Release large buffers and trigger GC to free memory
	img = nil
	data = nil

	ReleaseBuffer()

	runtime.GC()
	debug.FreeOSMemory()

	return &core.ConvertResult{
		OutputPath: outPath,
		Quality:    quality,
		FinalSize:  finalSize,
	}, nil
}
