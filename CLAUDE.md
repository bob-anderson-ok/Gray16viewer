# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Gray16viewer is a Go application for viewing and processing 16-bit grayscale PNG images. 
It uses the Fyne GUI toolkit for display of image matrices 
commonly used in scientific/astronomical image processing.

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
- Creates a Fyne window with interactive black/white level controls (spinners) for adjusting contrast

**imageFuncs.go** - Image processing utilities
- `MatrixToGrayViewLevels()` - Converts float64 matrix to 8-bit grayscale using absolute black/white levels for contrast control

## Key Dependencies

- **fyne.io/fyne/v2** - Cross-platform GUI toolkit
- Go 1.24+

## Data Flow

1. Load PNG → 2D float64 matrix (preserving 16-bit precision)
2. Apply black/white level stretch for visualization (user-adjustable via spinners)
3. Display in Fyne canvas with ImageFillContain mode
