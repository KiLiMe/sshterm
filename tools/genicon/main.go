// Command genicon draws resources/icon.png, the app's icon: a Fluent (WinUI 3)
// plate with a dark terminal window inset in it, the prompt in the accent
// gradient, and a connection dot with an arc beside it. It is drawn rather than
// kept as a binary so the shape is reviewable, and re-run by hand when the look
// changes:
//
//	go run ./tools/genicon
//
// mygo reads resources/icon.png on its own (a square PNG, 1024x1024 is what it
// wants) and renders the Windows, macOS and Linux icons from it.
//
// Every coordinate below is in the design grid of 256 units; the canvas is 4x
// the output size, so one design unit is 16 canvas pixels and the downsample at
// the end does the antialiasing.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const (
	view = 256  // the design grid
	size = 1024 // what mygo wants
	ss   = 4    // supersampled
	k    = float64(size) / view * ss
)

// The design's colors, straight from the SVG this was drawn after.
const (
	plateTop    = 0x3e4754
	plateBottom = 0x272d36
	plateEdge   = 0x64748b
	winTop      = 0x20242b
	winBottom   = 0x15181e
	accentLight = 0x60cdff
	accentDeep  = 0x2899f5
)

func main() {
	c := newCanvas(size*ss, size*ss)
	draw(c)

	f, err := os.Create("resources/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, downsample(c, ss)); err != nil {
		log.Fatal(err)
	}
}

// draw paints the icon: the plate with its shadow, the window inset in it with
// its own shadow, then the prompt, the cursor and the connection badge.
func draw(c *canvas) {
	// The plate: a rounded square in a restrained graphite gradient, edged with
	// a hairline so it reads as a surface and not as a hole.
	plate := box{24, 24, 232, 232}
	drop(c, plate, 42, 6, 6, 0.34)
	fillRound(c, plate, 42, diag(plate, stop{0, hex(plateTop, 1)}, stop{1, hex(plateBottom, 1)}))
	strokeRound(c, box{25, 25, 231, 231}, 41, 2, solid(hex(plateEdge, 0.45)))

	// The terminal window: deeper than the plate, lit along its top-left edge.
	win := box{40, 40, 216, 216}
	drop(c, win, 30, 5, 5, 0.46)
	fillRound(c, win, 30, diag(win, stop{0, hex(winTop, 1)}, stop{1, hex(winBottom, 1)}))
	strokeRound(c, box{41, 41, 215, 215}, 29, 1.6, diag(box{41, 41, 215, 215},
		stop{0, hex(0xffffff, 0.32)},
		stop{0.5, hex(0xffffff, 0.06)},
		stop{1, hex(0x000000, 0.20)},
	))

	// The prompt: ">", two strokes with round ends (a round join and a round cap
	// are the same disc, so the corner comes out right), in the accent gradient.
	prompt := box{70, 93, 109, 160}
	accent := diag(prompt, stop{0, hex(accentLight, 1)}, stop{1, hex(accentDeep, 1)})
	seg(c, 70, 93, 109, 126, 18, accent)
	seg(c, 109, 126, 70, 160, 18, accent)

	// The cursor.
	fillRound(c, box{121, 147, 165, 164}, 9, solid(hex(0xffffff, 1)))

	// The connection badge: a node, and an arc of it at three-quarters of the
	// ring — the shell is somewhere else, and it is up.
	dot := box{163, 72, 191, 100}
	disc(c, 177, 86, 14, diag(dot, stop{0, hex(accentLight, 1)}, stop{1, hex(accentDeep, 1)}))
	arc(c, 177, 86, 29, 180, 270, 7.5, solid(hex(0xffffff, 1)))
}

// box is a rectangle in design units.
type box struct{ x0, y0, x1, y1 float64 }

// rgba is a straight-alpha color, components in 0..1.
type rgba struct{ r, g, b, a float64 }

func hex(v uint32, a float64) rgba {
	return rgba{float64(v>>16&0xff) / 255, float64(v>>8&0xff) / 255, float64(v&0xff) / 255, a}
}

// over is src over dst.
func over(dst, src rgba) rgba {
	oa := src.a + dst.a*(1-src.a)
	if oa <= 0 {
		return rgba{}
	}
	f := func(s, d float64) float64 { return (s*src.a + d*dst.a*(1-src.a)) / oa }
	return rgba{f(src.r, dst.r), f(src.g, dst.g), f(src.b, dst.b), oa}
}

func mix(a, b rgba, t float64) rgba {
	return rgba{
		a.r + (b.r-a.r)*t,
		a.g + (b.g-a.g)*t,
		a.b + (b.b-a.b)*t,
		a.a + (b.a-a.a)*t,
	}
}

// canvas is the drawing surface, in canvas pixels, straight alpha.
type canvas struct {
	w, h int
	pix  []rgba
}

func newCanvas(w, h int) *canvas { return &canvas{w, h, make([]rgba, w*h)} }

func (c *canvas) blend(x, y int, s rgba) {
	if s.a <= 0 {
		return
	}
	i := y*c.w + x
	c.pix[i] = over(c.pix[i], s)
}

// fill walks the box (design units) and blends whatever f returns; alpha 0
// leaves the pixel alone.
func (c *canvas) fill(x0, y0, x1, y1 float64, f func(x, y float64) rgba) {
	ix0 := max(int(math.Floor(x0*k)), 0)
	iy0 := max(int(math.Floor(y0*k)), 0)
	ix1 := min(int(math.Ceil(x1*k)), c.w)
	iy1 := min(int(math.Ceil(y1*k)), c.h)
	for y := iy0; y < iy1; y++ {
		for x := ix0; x < ix1; x++ {
			c.blend(x, y, f((float64(x)+0.5)/k, (float64(y)+0.5)/k))
		}
	}
}

// sdfRound is the signed distance from (x, y) to the rounded rectangle: negative
// inside, and it is what both the fills and the strokes are built from.
func sdfRound(x, y float64, b box, r float64) float64 {
	hx := (b.x1-b.x0)/2 - r
	hy := (b.y1-b.y0)/2 - r
	qx := math.Abs(x-(b.x0+b.x1)/2) - hx
	qy := math.Abs(y-(b.y0+b.y1)/2) - hy
	return math.Hypot(math.Max(qx, 0), math.Max(qy, 0)) + math.Min(math.Max(qx, qy), 0) - r
}

func fillRound(c *canvas, b box, r float64, col func(x, y float64) rgba) {
	c.fill(b.x0, b.y0, b.x1, b.y1, func(x, y float64) rgba {
		if sdfRound(x, y, b, r) <= 0 {
			return col(x, y)
		}
		return rgba{}
	})
}

// strokeRound paints the band w wide centred on the box's edge, the way an SVG
// stroke of that width sits.
func strokeRound(c *canvas, b box, r, w float64, col func(x, y float64) rgba) {
	m := w / 2
	c.fill(b.x0-m, b.y0-m, b.x1+m, b.y1+m, func(x, y float64) rgba {
		if math.Abs(sdfRound(x, y, b, r)) <= m {
			return col(x, y)
		}
		return rgba{}
	})
}

// distSeg is the distance from (x, y) to the segment (ax, ay)-(bx, by).
func distSeg(x, y, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	if dx == 0 && dy == 0 {
		return math.Hypot(x-ax, y-ay)
	}
	t := ((x-ax)*dx + (y-ay)*dy) / (dx*dx + dy*dy)
	t = math.Min(math.Max(t, 0), 1)
	return math.Hypot(x-(ax+t*dx), y-(ay+t*dy))
}

// seg draws the stroke of width w, its ends round.
func seg(c *canvas, ax, ay, bx, by, w float64, col func(x, y float64) rgba) {
	m := w / 2
	c.fill(min(ax, bx)-m, min(ay, by)-m, max(ax, bx)+m, max(ay, by)+m, func(x, y float64) rgba {
		if distSeg(x, y, ax, ay, bx, by) <= m {
			return col(x, y)
		}
		return rgba{}
	})
}

func disc(c *canvas, cx, cy, r float64, col func(x, y float64) rgba) {
	c.fill(cx-r, cy-r, cx+r, cy+r, func(x, y float64) rgba {
		if math.Hypot(x-cx, y-cy) <= r {
			return col(x, y)
		}
		return rgba{}
	})
}

// arc draws the stroke of the circle between the angles a0 and a1 (degrees,
// clockwise on screen, 0 pointing right), its ends round.
func arc(c *canvas, cx, cy, r, a0, a1, w float64, col func(x, y float64) rgba) {
	m := w / 2
	on := func(deg, x, y float64) bool {
		rad := deg * math.Pi / 180
		return math.Hypot(x-(cx+r*math.Cos(rad)), y-(cy+r*math.Sin(rad))) <= m
	}
	c.fill(cx-r-m, cy-r-m, cx+r+m, cy+r+m, func(x, y float64) rgba {
		ang := math.Atan2(y-cy, x-cx) * 180 / math.Pi
		if ang < 0 {
			ang += 360
		}
		if ang >= a0 && ang <= a1 {
			if math.Abs(math.Hypot(x-cx, y-cy)-r) <= m {
				return col(x, y)
			}
			return rgba{}
		}
		// Outside the sweep only the round ends reach.
		if on(a0, x, y) || on(a1, x, y) {
			return col(x, y)
		}
		return rgba{}
	})
}

// drop paints the shadow the design's feDropShadow makes: the silhouette, black
// at opacity, moved down by dy and blurred with a Gaussian of std sigma. The
// shape is a rounded rectangle and therefore convex, so the blurred coverage at
// distance d from its edge is the half-plane answer, 0.5*erfc(d/(sigma*sqrt2)).
func drop(c *canvas, b box, r, dy, sigma, opacity float64) {
	m := 3 * sigma
	c.fill(b.x0-m, b.y0-m+dy, b.x1+m, b.y1+m+dy, func(x, y float64) rgba {
		d := sdfRound(x, y-dy, b, r)
		return rgba{0, 0, 0, opacity * 0.5 * math.Erfc(d/(sigma*math.Sqrt2))}
	})
}

// stop is one stop of a linear gradient.
type stop struct {
	at float64
	c  rgba
}

// diag is the gradient the design uses everywhere: 0%,0% to 100%,100% of the
// box, i.e. the color is the projection onto the box's diagonal.
func diag(b box, stops ...stop) func(x, y float64) rgba {
	w, h := b.x1-b.x0, b.y1-b.y0
	v := w*w + h*h
	return func(x, y float64) rgba {
		t := ((x-b.x0)*w + (y-b.y0)*h) / v
		t = math.Max(0, math.Min(1, t))
		for i := 1; i < len(stops); i++ {
			if t <= stops[i].at {
				span := stops[i].at - stops[i-1].at
				if span <= 0 {
					return stops[i].c
				}
				return mix(stops[i-1].c, stops[i].c, (t-stops[i-1].at)/span)
			}
		}
		return stops[len(stops)-1].c
	}
}

func solid(col rgba) func(x, y float64) rgba {
	return func(x, y float64) rgba { return col }
}

// downsample averages each n×n block of src into one pixel of the result, in
// premultiplied space so the transparent corners stay clean.
func downsample(src *canvas, n int) *image.RGBA {
	w, h := src.w/n, src.h/n
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b, a float64
			for dy := 0; dy < n; dy++ {
				for dx := 0; dx < n; dx++ {
					p := src.pix[(y*n+dy)*src.w+x*n+dx]
					r += p.r * p.a
					g += p.g * p.a
					b += p.b * p.a
					a += p.a
				}
			}
			if a == 0 {
				continue
			}
			px := float64(n * n)
			dst.SetRGBA(x, y, color.RGBA{
				uint8(r / a * 255), uint8(g / a * 255), uint8(b / a * 255), uint8(a / px * 255),
			})
		}
	}
	return dst
}
