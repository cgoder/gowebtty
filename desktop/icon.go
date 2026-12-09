package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// trayIcon draws a `>_` glyph. macOS template images must be pure black with
// alpha; the system tints them for light and dark menu bars.
func trayIcon() []byte {
	const size = 32
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	black := color.RGBA{0, 0, 0, 255}

	stroke(img, 8, 10, 15, 16, black)
	stroke(img, 15, 16, 8, 22, black)
	stroke(img, 18, 22, 26, 22, black)

	var buf bytes.Buffer
	png.Encode(&buf, img)
	return buf.Bytes()
}

func stroke(img *image.RGBA, x0, y0, x1, y1 int, c color.Color) {
	dx, dy := abs(x1-x0), abs(y1-y0)
	steps := dx
	if dy > steps {
		steps = dy
	}
	for i := 0; i <= steps; i++ {
		x, y := x0, y0
		if steps > 0 {
			x = x0 + (x1-x0)*i/steps
			y = y0 + (y1-y0)*i/steps
		}
		for ox := 0; ox < 2; ox++ {
			for oy := 0; oy < 2; oy++ {
				img.Set(x+ox, y+oy, c)
			}
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
