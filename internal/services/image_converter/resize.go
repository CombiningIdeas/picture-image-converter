package image_converter

import (
	"image"
	"sync"

	"golang.org/x/image/draw"
)

var (
	reusableRGBA *image.RGBA // reusable RGBA buffer for image scaling
	rgbaMutex    sync.Mutex  // mutex to protect concurrent access to reusableRGBA
)

// getReusableRGBA returns an RGBA buffer of the given size, reusing an existing one if possible
func getReusableRGBA(width, height int) *image.RGBA {
	rgbaMutex.Lock()
	defer rgbaMutex.Unlock()

	if reusableRGBA != nil {
		bounds := reusableRGBA.Bounds()

		// If the existing buffer has the exact required size, reuse it
		if bounds.Dx() == width && bounds.Dy() == height {
			return reusableRGBA
		}

		// Otherwise discard the old buffer and allocate a new one
		reusableRGBA = nil
	}

	newRGBA := image.NewRGBA(image.Rect(0, 0, width, height))
	reusableRGBA = newRGBA

	return newRGBA
}

// ReleaseBuffer clears the reusable buffer if it exceeds 50 MB to free memory
func ReleaseBuffer() {
	rgbaMutex.Lock()
	defer rgbaMutex.Unlock()

	if reusableRGBA != nil {
		bounds := reusableRGBA.Bounds()

		// 4 bytes per pixel (RGBA). Free if larger than 50 MB
		if int64(bounds.Dx()*bounds.Dy()*4) > 50*1024*1024 {
			reusableRGBA = nil
		}
	}
}

// resizeImage scales the image to fit within the given width and height while preserving aspect ratio
// Uses CatmullRom interpolation for high quality
func resizeImage(img image.Image, width, height int) image.Image {
	srcBounds := img.Bounds()
	srcW, srcH := srcBounds.Dx(), srcBounds.Dy()

	// If no constraints, return original
	if width == 0 && height == 0 {
		return img
	}

	// Calculate missing dimension while preserving aspect ratio
	if width > 0 && height == 0 {
		height = int(float64(srcH) * float64(width) / float64(srcW))
	} else if height > 0 && width == 0 {
		width = int(float64(srcW) * float64(height) / float64(srcH))
	} else if width > 0 && height > 0 {
		// Both dimensions given: fit inside the box, preserving aspect ratio
		ratioW := float64(width) / float64(srcW)
		ratioH := float64(height) / float64(srcH)
		ratio := ratioW
		if ratioH < ratioW {
			ratio = ratioH
		}
		width = int(float64(srcW) * ratio)
		height = int(float64(srcH) * ratio)
	}

	// Ensure minimum size of 1 pixel
	if width <= 0 {
		width = 1
	}
	if height <= 0 {
		height = 1
	}

	// Perform high-quality scaling using CatmullRom
	dst := getReusableRGBA(width, height)
	draw.CatmullRom.Scale(dst, dst.Bounds(), img, img.Bounds(), draw.Over, nil)

	return dst
}
