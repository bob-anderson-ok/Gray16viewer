# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

LCextractor is a Go application for viewing and processing 16-bit grayscale PNG images. It uses the Fyne GUI toolkit for display and includes utilities for image matrix operations commonly used in scientific/astronomical image processing (light curve extraction context suggested by the name).

## Build and Run Commands

```bash
# Build the application
go build

# Run with an image file
go run . <image.png>

# Example with the included test image
go run . occultImage16bit.png
```

## Architecture

**main.go** - Entry point and GUI setup
- `readGray16PNG()` - Loads 16-bit grayscale PNG into a float64 matrix
- Creates a Fyne window to display the processed image

**imageFuncs.go** - Image processing utilities
- `MatrixToGray16Data()` - Converts float64 matrix to 16-bit grayscale with fixed scaling
- `MatrixToGrayViewPercentile()` - Converts matrix to 8-bit with percentile-based contrast stretch (used for display)
- `interpolate()` - Bilinear interpolation for subpixel sampling
- Various matrix/complex number utilities for image transformations
- PNG save functions: `SaveGrayPNG()`, `SaveGray16PNG()`

## Key Dependencies

- **fyne.io/fyne/v2** - Cross-platform GUI toolkit
- Go 1.24+

## Data Flow

1. Load PNG → 2D float64 matrix (preserving 16-bit precision)
2. Apply percentile stretch for visualization
3. Display in Fyne canvas with ImageFillContain mode
