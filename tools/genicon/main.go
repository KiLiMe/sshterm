// Command genicon draws resources/icon.png, the app's icon: a dark rounded
// square with a prompt and a cursor on it. It is drawn rather than kept as a
// binary so the shape is reviewable, and re-run by hand when the look changes:
//
//	go run ./tools/genicon
//
// mygo reads resources/icon.png on its own (a square PNG, 1024x1024 is what it
// wants) and renders the Windows, macOS and Linux icons from it.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

// The icon, in the colors the window uses: a near-black plate, the prompt and
// the cursor in the accent.
const (
	size   = 1024
	scale  = 4 // supersampled, so the edges come out smooth
	plate  = 0x1b1d23
	accent = 0x2fbf9f
)

func main() {
	big := image.NewRGBA(image.Rect(0, 0, size*scale, size*scale))
	// The plate: a rounded square, inset so the icon has room to breathe.
	rounded(big, 64*scale, 64*scale, 960*scale, 960*scale, 200*scale, rgb(plate))
	// The prompt: ">", two strokes with round ends.
	seg(big, 372*scale, 344*scale, 556*scale, 512*scale, 76*scale, rgb(accent))
	seg(big, 556*scale, 512*scale, 372*scale, 680*scale, 76*scale, rgb(accent))
	// The cursor: a block the width of a character.
	rounded(big, 616*scale, 620*scale, 796*scale, 692*scale, 24*scale, rgb(accent))

	out := downsample(big, scale)
	f, err := os.Create("resources/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, out); err != nil {
		log.Fatal(err)
	}
}

// rgb is a color of the icon, opaque.
func rgb(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

// rounded fills the rounded rectangle of the given corners with c: a pixel is
// in when it is inside the box and no farther than r from the nearest corner
// circle's center.
func rounded(dst *image.RGBA, x0, y0, x1, y1, r float64, c color.RGBA) {
	for y := int(y0); y < int(y1); y++ {
		for x := int(x0); x < int(x1); x++ {
			if inside(x, y, x0, y0, x1, y1, r) {
				dst.SetRGBA(x, y, c)
			}
		}
	}
}

// inside says whether (x, y) is in the rounded rectangle.
func inside(x, y int, x0, y0, x1, y1, r float64) bool {
	fx, fy := float64(x)+0.5, float64(y)+0.5
	if fx < x0 || fx > x1 || fy < y0 || fy > y1 {
		return false
	}
	cx := math.Min(math.Max(fx, x0+r), x1-r)
	cy := math.Min(math.Max(fy, y0+r), y1-r)
	return math.Hypot(fx-cx, fy-cy) <= r
}

// seg draws the stroke of width w from (ax, ay) to (bx, by), its ends round.
func seg(dst *image.RGBA, ax, ay, bx, by, w float64, c color.RGBA) {
	minX, maxX := int(math.Min(ax, bx)-w/2), int(math.Max(ax, bx)+w/2)
	minY, maxY := int(math.Min(ay, by)-w/2), int(math.Max(ay, by)+w/2)
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			if dist(x, y, ax, ay, bx, by) <= w/2 {
				dst.SetRGBA(x, y, c)
			}
		}
	}
}

// dist is the distance from (x, y) to the segment (ax, ay)-(bx, by).
func dist(x, y int, ax, ay, bx, by float64) float64 {
	px, py := float64(x)+0.5, float64(y)+0.5
	dx, dy := bx-ax, by-ay
	if dx == 0 && dy == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := ((px-ax)*dx + (py-ay)*dy) / (dx*dx + dy*dy)
	t = math.Min(math.Max(t, 0), 1)
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

// downsample averages each n×n block of src into one pixel of the result, in
// premultiplied space so the transparent corners stay clean.
func downsample(src *image.RGBA, n int) *image.RGBA {
	w, h := src.Bounds().Dx()/n, src.Bounds().Dy()/n
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, a float64
			for dy := 0; dy < n; dy++ {
				for dx := 0; dx < n; dx++ {
					c := src.RGBAAt(x*n+dx, y*n+dy)
					alpha := float64(c.A) / 255
					r += float64(c.R) * alpha
					g += float64(c.G) * alpha
					b += float64(c.B) * alpha
					a += alpha
				}
			}
			if a == 0 {
				continue
			}
			px := float64(n * n)
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r / a), G: uint8(g / a), B: uint8(b / a),
				A: uint8(a / px * 255),
			})
		}
	}
	return dst
}
