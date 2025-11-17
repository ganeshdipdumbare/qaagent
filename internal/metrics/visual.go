package metrics

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log/slog"
	"qaagent/pkg/types"
)

// VisualDiffComparator compares screenshots for visual differences
type VisualDiffComparator struct{}

// NewVisualDiffComparator creates a new visual diff comparator
func NewVisualDiffComparator() *VisualDiffComparator {
	return &VisualDiffComparator{}
}

// CompareScreenshots compares two screenshots and generates a diff
func (vdc *VisualDiffComparator) CompareScreenshots(before []byte, after []byte) (*types.VisualDiff, error) {
	slog.Info("Comparing screenshots for visual differences")

	// Decode images
	beforeImg, _, err := image.Decode(bytes.NewReader(before))
	if err != nil {
		return nil, fmt.Errorf("failed to decode before image: %w", err)
	}

	afterImg, _, err := image.Decode(bytes.NewReader(after))
	if err != nil {
		return nil, fmt.Errorf("failed to decode after image: %w", err)
	}

	// Get image bounds
	beforeBounds := beforeImg.Bounds()
	afterBounds := afterImg.Bounds()

	// Check if dimensions match
	if beforeBounds.Dx() != afterBounds.Dx() || beforeBounds.Dy() != afterBounds.Dy() {
		return &types.VisualDiff{
			Difference: 100.0, // 100% different if dimensions don't match
			BeforeImage: base64.StdEncoding.EncodeToString(before),
			AfterImage:  base64.StdEncoding.EncodeToString(after),
		}, nil
	}

	// Calculate pixel difference
	differentPixels := 0
	totalPixels := beforeBounds.Dx() * beforeBounds.Dy()

	// Create diff image
	diffImg := image.NewRGBA(beforeBounds)

	for y := beforeBounds.Min.Y; y < beforeBounds.Max.Y; y++ {
		for x := beforeBounds.Min.X; x < beforeBounds.Max.X; x++ {
			beforePixel := beforeImg.At(x, y)
			afterPixel := afterImg.At(x, y)

			if !pixelsEqual(beforePixel, afterPixel) {
				differentPixels++
				// Mark difference in red
				diffImg.Set(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			} else {
				diffImg.Set(x, y, beforePixel)
			}
		}
	}

	// Calculate difference percentage
	difference := float64(differentPixels) / float64(totalPixels) * 100.0

	// Encode diff image
	var diffBuf bytes.Buffer
	if err := png.Encode(&diffBuf, diffImg); err != nil {
		return nil, fmt.Errorf("failed to encode diff image: %w", err)
	}

	return &types.VisualDiff{
		BeforeImage: base64.StdEncoding.EncodeToString(before),
		AfterImage:  base64.StdEncoding.EncodeToString(after),
		DiffImage:   base64.StdEncoding.EncodeToString(diffBuf.Bytes()),
		Difference:  difference,
	}, nil
}

// pixelsEqual checks if two pixels are equal (with tolerance)
func pixelsEqual(p1, p2 color.Color) bool {
	r1, g1, b1, a1 := p1.RGBA()
	r2, g2, b2, a2 := p2.RGBA()

	// Allow small differences (tolerance of 5%)
	tolerance := uint32(3276) // approximately 5% of 65535

	return absDiff(r1, r2) <= tolerance &&
		absDiff(g1, g2) <= tolerance &&
		absDiff(b1, b2) <= tolerance &&
		absDiff(a1, a2) <= tolerance
}

// absDiff calculates absolute difference
func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}

// CreateVisualDiff creates a visual diff from step results
func (vdc *VisualDiffComparator) CreateVisualDiff(stepID string, beforeScreenshot []byte, afterScreenshot []byte) (*types.VisualDiff, error) {
	diff, err := vdc.CompareScreenshots(beforeScreenshot, afterScreenshot)
	if err != nil {
		return nil, err
	}

	diff.StepID = stepID
	return diff, nil
}

