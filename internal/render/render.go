package render

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Palette inspired by neon arcade cabinets: cyan hulls, violet accents and
// warning-red hostiles.
var (
	Cyan    = color.RGBA{0x35, 0xF2, 0xFF, 0xFF}
	Purple  = color.RGBA{0xA4, 0x5C, 0xFF, 0xFF}
	Green   = color.RGBA{0x58, 0xFF, 0xB1, 0xFF}
	Amber   = color.RGBA{0xFF, 0xCC, 0x66, 0xFF}
	Red     = color.RGBA{0xFF, 0x3B, 0x6B, 0xFF}
	Magenta = color.RGBA{0xFF, 0x66, 0xD6, 0xFF}
	White   = color.RGBA{0xE8, 0xF6, 0xFF, 0xFF}
	Dim     = color.RGBA{0x7C, 0x8B, 0xA8, 0xFF}
	Ink     = color.RGBA{0x05, 0x06, 0x10, 0xFF}
)

// HueColor maps simulation hue indices to palette colors.
func HueColor(hue int, alpha float64) color.RGBA {
	base := []color.RGBA{Cyan, Purple, Green, Amber, Red, Magenta}[((hue%6)+6)%6]
	return Fade(base, alpha)
}

// Fade premultiplies a palette color by alpha, matching Ebiten's expectations.
func Fade(c color.RGBA, alpha float64) color.RGBA {
	a := math.Max(0, math.Min(1, alpha))
	return color.RGBA{
		R: uint8(float64(c.R) * a),
		G: uint8(float64(c.G) * a),
		B: uint8(float64(c.B) * a),
		A: uint8(255 * a),
	}
}

// Renderer owns fonts, procedural textures and background state. It is not
// safe for concurrent use; the Ebitengine game loop is single threaded.
type Renderer struct {
	Fonts *Fonts

	glow     *ebiten.Image
	nebula   [3]*ebiten.Image
	vignette *ebiten.Image
	scene    *ebiten.Image

	stars    []star
	shooting []shootingStar
	clock    float64
}

type star struct {
	x, y  float64
	depth float64
	size  float64
	phase float64
}

type shootingStar struct {
	x, y   float64
	vx, vy float64
	life   float64
}

// New builds all procedural textures. It must run after the Ebitengine
// graphics context exists (inside RunGame or after the first frame).
func New() (*Renderer, error) {
	fonts, err := NewFonts()
	if err != nil {
		return nil, err
	}
	r := &Renderer{
		Fonts: fonts,
		glow:  makeGlow(256, 0.0),
		scene: ebiten.NewImage(1280, 720),
	}
	r.nebula[0] = makeGlow(512, 0)
	r.nebula[1] = makeGlow(512, 1)
	r.nebula[2] = makeGlow(512, 2)
	r.vignette = makeVignette(1280, 720)

	rng := uint32(0x9E3779B9)
	next := func() float64 {
		rng = rng*1664525 + 1013904223
		return float64(rng%100000) / 100000
	}
	for i := 0; i < 170; i++ {
		r.stars = append(r.stars, star{
			x:     next() * 1280,
			y:     next() * 720,
			depth: 0.25 + next()*0.95,
			size:  0.6 + next()*1.8,
			phase: next() * 6.28,
		})
	}
	return r, nil
}

// Clock returns the animation clock in seconds.
func (r *Renderer) Clock() float64 { return r.clock }

// Advance updates background animation. dt should be real frame time.
func (r *Renderer) Advance(dt float64, speed float64) {
	r.clock += dt
	for i := range r.stars {
		s := &r.stars[i]
		s.y += speed * s.depth * dt
		if s.y > 726 {
			s.y = -6
			s.x = math.Mod(s.x+r.clock*s.depth*13, 1280)
		}
	}
	for i := len(r.shooting) - 1; i >= 0; i-- {
		s := &r.shooting[i]
		s.x += s.vx * dt
		s.y += s.vy * dt
		s.life -= dt
		if s.life <= 0 {
			r.shooting = append(r.shooting[:i], r.shooting[i+1:]...)
		}
	}
	if len(r.shooting) < 2 && math.Mod(r.clock, 6.5) < dt {
		r.shooting = append(r.shooting, shootingStar{
			x:    200 + math.Mod(r.clock*137, 900),
			y:    -20,
			vx:   280,
			vy:   190,
			life: 1.1,
		})
	}
}

func (r *Renderer) DrawBackground(dst *ebiten.Image) {
	dst.Fill(Ink)

	// Slow additive nebulae.
	blobs := []struct {
		idx   int
		x, y  float64
		size  float64
		alpha float64
	}{
		{0, 240 + math.Sin(r.clock*0.045)*80, 190 + math.Cos(r.clock*0.033)*50, 760, 0.20},
		{1, 1020 + math.Cos(r.clock*0.039)*90, 280 + math.Sin(r.clock*0.05)*60, 680, 0.17},
		{2, 700 + math.Sin(r.clock*0.027)*140, 620, 820, 0.11},
	}
	for _, b := range blobs {
		op := &ebiten.DrawImageOptions{}
		scale := b.size / 512
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(b.x-b.size/2, b.y-b.size/2)
		op.ColorScale.ScaleAlpha(float32(b.alpha))
		op.Blend = ebiten.BlendLighter
		dst.DrawImage(r.nebula[b.idx], op)
	}

	for _, s := range r.stars {
		twinkle := 0.45 + 0.55*math.Sin(r.clock*2.1+s.phase)
		a := (0.25 + 0.6*s.depth) * twinkle
		clr := Fade(White, a)
		if s.depth > 0.9 {
			r.DrawGlow(dst, s.x, s.y, s.size*3.2, Fade(Cyan, a*0.55))
		}
		vector.DrawFilledCircle(dst, float32(s.x), float32(s.y), float32(s.size), clr, true)
	}

	for _, s := range r.shooting {
		a := math.Max(0, s.life)
		vector.StrokeLine(dst, float32(s.x), float32(s.y),
			float32(s.x-s.vx*0.08), float32(s.y-s.vy*0.08), 1.6, Fade(Cyan, a*0.8), true)
	}
}

func (r *Renderer) DrawVignette(dst *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	dst.DrawImage(r.vignette, op)
}

// DrawGlow draws an additive radial glow centred at (x, y).
func (r *Renderer) DrawGlow(dst *ebiten.Image, x, y, radius float64, clr color.RGBA) {
	if radius <= 0 || clr.A == 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	scale := radius * 2 / 256
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(x-radius, y-radius)
	op.ColorScale.ScaleWithColor(clr)
	op.Blend = ebiten.BlendLighter
	dst.DrawImage(r.glow, op)
}

// Text draws left-aligned text with its top-left corner at (x, y).
func (r *Renderer) Text(dst *ebiten.Image, s string, x, y, size float64, clr color.Color, bold bool) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.LineSpacing = size * 1.25
	op.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, r.Fonts.Face(size, bold), op)
}

// TextCenter draws horizontally centred text.
func (r *Renderer) TextCenter(dst *ebiten.Image, s string, cx, y, size float64, clr color.Color, bold bool) {
	w, _ := r.Measure(s, size, bold)
	r.Text(dst, s, cx-w/2, y, size, clr, bold)
}

// TextRight draws right-aligned text ending at x.
func (r *Renderer) TextRight(dst *ebiten.Image, s string, x, y, size float64, clr color.Color, bold bool) {
	w, _ := r.Measure(s, size, bold)
	r.Text(dst, s, x-w, y, size, clr, bold)
}

// Measure returns the rendered size of a single line.
func (r *Renderer) Measure(s string, size float64, bold bool) (float64, float64) {
	return text.Measure(s, r.Fonts.Face(size, bold), size*1.25)
}

// GlowText draws a soft halo behind text.
func (r *Renderer) GlowText(dst *ebiten.Image, s string, x, y, size float64, clr, glow color.RGBA, bold bool) {
	for i := 3; i >= 1; i-- {
		off := float64(i) * 1.2
		r.Text(dst, s, x+off, y, size, Fade(glow, 0.10), bold)
		r.Text(dst, s, x-off, y+off*0.7, size, Fade(glow, 0.07), bold)
	}
	r.Text(dst, s, x, y, size, clr, bold)
}

// GlowTextCenter is GlowText with horizontal centring.
func (r *Renderer) GlowTextCenter(dst *ebiten.Image, s string, cx, y, size float64, clr, glow color.RGBA, bold bool) {
	w, _ := r.Measure(s, size, bold)
	r.GlowText(dst, s, cx-w/2, y, size, clr, glow, bold)
}

// makeGlow builds a premultiplied radial falloff texture. tint selects a
// palette hue; 0 keeps it white.
func makeGlow(size int, tint int) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	base := color.RGBA{255, 255, 255, 255}
	if tint > 0 {
		base = []color.RGBA{Cyan, Purple, Magenta}[tint-1]
	}
	cx, cy := float64(size)/2, float64(size)/2
	radius := float64(size) / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / radius
			if d >= 1 {
				continue
			}
			a := math.Pow(1-d, 2.4)
			img.SetRGBA(x, y, color.RGBA{
				R: uint8(float64(base.R) * a * 0.9),
				G: uint8(float64(base.G) * a * 0.9),
				B: uint8(float64(base.B) * a * 0.9),
				A: uint8(a * 235),
			})
		}
	}
	return ebiten.NewImageFromImage(img)
}

func makeVignette(w, h int) *ebiten.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	cx, cy := float64(w)/2, float64(h)/2
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dx := (float64(x) - cx) / cx
			dy := (float64(y) - cy) / cy
			d := math.Sqrt(dx*dx*0.75 + dy*dy)
			a := math.Max(0, d-0.55) * 0.85
			if a <= 0 {
				continue
			}
			a = math.Min(0.72, a)
			img.SetRGBA(x, y, color.RGBA{A: uint8(a * 255)})
		}
	}
	return ebiten.NewImageFromImage(img)
}

// Layer returns the offscreen scene target used for screen shake.
func (r *Renderer) Layer() *ebiten.Image { return r.scene }
