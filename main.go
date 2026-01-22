package main

import (
	"fmt"
	"image/png"
	"os"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func readGray16PNG(filename string) ([][]float64, error) {
	f, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	img, err := png.Decode(f)
	if err != nil {
		return nil, err
	}

	bounds := img.Bounds()
	width, height := bounds.Dx(), bounds.Dy()

	pixels := make([][]float64, height)
	for y := 0; y < height; y++ {
		pixels[y] = make([]float64, width)
		for x := 0; x < width; x++ {
			gray := img.At(bounds.Min.X+x, bounds.Min.Y+y)
			r, _, _, _ := gray.RGBA()
			pixels[y][x] = float64(r)
		}
	}

	return pixels, nil
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: Gray16Viewer <image16bitgray.png>")
		return
	}

	pixels, err := readGray16PNG(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("Loaded image wit size: %d x %d\n", len(pixels[0]), len(pixels))

	a := app.New()
	w := a.NewWindow("Gray16 Viewer")

	// Current contrast levels (16-bit range)
	blackLevel := 0.0
	whiteLevel := 4500.0
	const step = 100.0

	// Create initial image
	grayImg, err := MatrixToGrayViewLevels(pixels, blackLevel, whiteLevel)
	if err != nil {
		fmt.Println("Error converting to gray:", err)
		return
	}
	img := canvas.NewImageFromImage(grayImg)
	img.FillMode = canvas.ImageFillContain

	// Function to update the displayed image
	updateImage := func() {
		if blackLevel >= whiteLevel {
			return
		}
		newImg, err := MatrixToGrayViewLevels(pixels, blackLevel, whiteLevel)
		if err != nil {
			return
		}
		img.Image = newImg
		img.Refresh()
	}

	// Helper to create a spinner (entry + buttons)
	makeSpinner := func(value *float64, entry *widget.Entry) *fyne.Container {
		decBtn := widget.NewButton("-", func() {
			*value -= step
			if *value < 0 {
				*value = 0
			}
			entry.SetText(fmt.Sprintf("%.0f", *value))
		})
		incBtn := widget.NewButton("+", func() {
			*value += step
			if *value > 65535 {
				*value = 65535
			}
			entry.SetText(fmt.Sprintf("%.0f", *value))
		})
		// Make entry wider
		entryContainer := container.NewGridWrap(fyne.NewSize(150, entry.MinSize().Height), entry)
		return container.NewHBox(decBtn, entryContainer, incBtn)
	}

	// Black level spinner
	blackEntry := widget.NewEntry()
	blackEntry.SetText(fmt.Sprintf("%.0f", blackLevel))
	blackEntry.OnChanged = func(s string) {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || v < 0 || v > 65535 {
			return
		}
		blackLevel = v
		updateImage()
	}
	blackSpinner := makeSpinner(&blackLevel, blackEntry)

	// White level spinner
	whiteEntry := widget.NewEntry()
	whiteEntry.SetText(fmt.Sprintf("%.0f", whiteLevel))
	whiteEntry.OnChanged = func(s string) {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || v < 0 || v > 65535 {
			return
		}
		whiteLevel = v
		updateImage()
	}
	whiteSpinner := makeSpinner(&whiteLevel, whiteEntry)

	// Layout controls
	controls := container.NewHBox(
		widget.NewLabel("Black:"),
		blackSpinner,
		widget.NewLabel("White:"),
		whiteSpinner,
	)

	// Main layout: image on top, controls at bottom
	content := container.NewBorder(nil, controls, nil, nil, img)

	w.SetContent(content)
	w.Resize(fyne.NewSize(600, 700))
	w.ShowAndRun()
}
