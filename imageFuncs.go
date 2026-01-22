package main

import (
	"errors"
	"image"
	"math"
)

// MatrixToGrayViewLevels converts matrix to 8-bit grayscale using absolute black/white levels.
// Values <= blackLevel map to 0, values >= whiteLevel map to 255.
func MatrixToGrayViewLevels(m [][]float64, blackLevel, whiteLevel float64) (*image.Gray, error) {
	if len(m) == 0 || len(m[0]) == 0 {
		return nil, errors.New("empty matrix")
	}
	h := len(m)
	w := len(m[0])
	for y := 1; y < h; y++ {
		if len(m[y]) != w {
			return nil, errors.New("ragged matrix")
		}
	}
	if blackLevel >= whiteLevel {
		return nil, errors.New("blackLevel must be < whiteLevel")
	}

	img := image.NewGray(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		row := y * img.Stride
		for x := 0; x < w; x++ {
			v := m[y][x]
			if math.IsNaN(v) || math.IsInf(v, 0) {
				img.Pix[row+x] = 0
				continue
			}
			t := (v - blackLevel) / (whiteLevel - blackLevel)
			if t < 0 {
				t = 0
			} else if t > 1 {
				t = 1
			}
			img.Pix[row+x] = uint8(math.Round(t * 255.0))
		}
	}
	return img, nil
}
