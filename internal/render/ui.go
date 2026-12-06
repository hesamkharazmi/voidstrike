package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hesamkharazmi/voidstrike/internal/core"
)

// Panel draws a translucent HUD panel with corner brackets.
func (r *Renderer) Panel(dst *ebiten.Image, x, y, w, h float64, accent color.RGBA) {
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), Fade(Ink, 0.62), false)
	vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(h), 1, Fade(accent, 0.35), false)
	const corner = 12.0
	// Top-left and bottom-right brackets add a technical feel without noise.
	vector.StrokeLine(dst, float32(x), float32(y), float32(x+corner), float32(y), 2, accent, true)
	vector.StrokeLine(dst, float32(x), float32(y), float32(x), float32(y+corner), 2, accent, true)
	vector.StrokeLine(dst, float32(x+w), float32(y+h), float32(x+w-corner), float32(y+h), 2, accent, true)
	vector.StrokeLine(dst, float32(x+w), float32(y+h), float32(x+w), float32(y+h-corner), 2, accent, true)
}

// MenuItem draws one selectable menu row and returns its bounds.
func (r *Renderer) MenuItem(dst *ebiten.Image, x, y, w, h float64, label string, selected bool, t float64) {
	if selected {
		slide := math.Sin(t*4) * 3
		vector.DrawFilledRect(dst, float32(x-10+slide), float32(y), float32(w+20), float32(h), Fade(Cyan, 0.07), false)
		vector.StrokeLine(dst, float32(x-12+slide), float32(y+4), float32(x-12+slide), float32(y+h-4), 2.4, Fade(Cyan, 0.9), true)
		vector.StrokeLine(dst, float32(x+w+12+slide), float32(y+4), float32(x+w+12+slide), float32(y+h-4), 2.4, Fade(Cyan, 0.9), true)
		r.GlowText(dst, label, x, y+12, 24, White, Cyan, true)
	} else {
		r.Text(dst, label, x, y+12, 24, Fade(Dim, 0.85), true)
	}
}

// DrawLogo renders the VOIDSTRIKE wordmark.
func (r *Renderer) DrawLogo(dst *ebiten.Image, cx, cy, t float64) {
	bob := math.Sin(t*1.4) * 4
	y := cy + bob

	r.DrawShipEmblem(dst, cx, y-96, 1.35, t)

	voidW, _ := r.Measure("VOID", 78, true)
	strikeW, _ := r.Measure("STRIKE", 78, true)
	total := voidW + strikeW + 6
	start := cx - total/2

	for i := 2; i >= 1; i-- {
		off := float64(i) * 2
		r.Text(dst, "VOID", start+off, y+off, 78, Fade(Purple, 0.10), true)
		r.Text(dst, "STRIKE", start+voidW+6+off, y+off, 78, Fade(Cyan, 0.10), true)
	}
	r.Text(dst, "VOID", start, y, 78, Cyan, true)
	r.Text(dst, "STRIKE", start+voidW+6, y, 78, Purple, true)

	sub := "N E O N   D O G F I G H T   P R O T O C O L"
	r.TextCenter(dst, sub, cx, y+92, 14, Fade(Dim, 0.9), false)

	half := total/2 + 30
	vector.StrokeLine(dst, float32(cx-half-90), float32(y+112), float32(cx-half), float32(y+112), 1, Fade(Cyan, 0.35), true)
	vector.StrokeLine(dst, float32(cx+half), float32(y+112), float32(cx+half+90), float32(y+112), 1, Fade(Purple, 0.35), true)
}

// DrawShipEmblem draws a stylised ship used on the title screen.
func (r *Renderer) DrawShipEmblem(dst *ebiten.Image, cx, cy, scale, t float64) {
	r.DrawGlow(dst, cx, cy, 95*scale, Fade(Cyan, 0.16))
	angle := math.Sin(t*0.8) * 0.06
	pos := core.V(cx, cy)
	pts := []core.Vec2{
		{34, 0}, {8, 10}, {-16, 28}, {-24, 15}, {-14, 5}, {-18, 0},
		{-14, -5}, {-24, -15}, {-16, -28}, {8, -10},
	}
	for i, p := range pts {
		pts[i] = p.Mul(scale)
	}
	r.poly(dst, pos, angle, pts, Fade(Cyan, 0.14), Fade(Cyan, 0.9), 2)
	cockpit := []core.Vec2{{16, 0}, {2, 5}, {2, -5}}
	for i, p := range cockpit {
		cockpit[i] = p.Mul(scale)
	}
	r.poly(dst, pos, angle, cockpit, Fade(Purple, 0.8), Fade(White, 0.7), 1)

	flame := 26*scale + math.Sin(t*20)*5
	back := core.FromAngle(angle + math.Pi)
	tip := pos.Add(back.Mul(flame + 30*scale))
	r.DrawGlow(dst, tip.X, tip.Y, 40*scale, Fade(Amber, 0.25))
	flamePts := []core.Vec2{{0, 7 * scale}, {-flame, 0}, {0, -7 * scale}}
	r.poly(dst, pos.Add(back.Mul(18*scale)), angle, flamePts, Fade(Amber, 0.35), Fade(Cyan, 0.35), 1.2)
}

// DrawFooter renders a dim control hint line.
func (r *Renderer) DrawFooter(dst *ebiten.Image, text string) {
	r.TextCenter(dst, text, 640, 684, 13, Fade(Dim, 0.65), false)
}

// OverlayDark dims the scene behind modal panels.
func (r *Renderer) OverlayDark(dst *ebiten.Image, alpha float64) {
	vector.DrawFilledRect(dst, 0, 0, 1280, 720, Fade(Ink, alpha), false)
}

// StatRow draws a label/value pair used on the game-over screen.
func (r *Renderer) StatRow(dst *ebiten.Image, x, y float64, label string, value string, clr color.RGBA) {
	r.Text(dst, label, x, y, 13, Fade(Dim, 0.9), true)
	r.TextRight(dst, value, x+260, y-2, 20, clr, true)
}
