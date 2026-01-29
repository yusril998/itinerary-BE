package utils

import (
	"bytes"
	"image/jpeg"

	"github.com/disintegration/imaging"
)

// OptimizeImage resizes and compresses an image to JPEG format
func OptimizeImage(data []byte, targetWidth int, quality int) ([]byte, error) {
	// Decode image from byte slice
	img, err := imaging.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	// Resize image ensuring the width is targetWidth and height is preserved (aspect ratio kept)
	// Lanczos filter provides high quality resampling
	// If original width is smaller than target, we can skip resizing or upsizing.
	// Usually for optimization, we only downsize.
	if img.Bounds().Dx() > targetWidth {
		img = imaging.Resize(img, targetWidth, 0, imaging.Lanczos)
	}

	// Create a buffer to store the compressed image
	var buf bytes.Buffer

	// Encode to JPEG with specified quality
	err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
