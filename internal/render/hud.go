package render

import (
	"fmt"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hesamkharazmi/voidstrike/internal/core"
)

// DrawHUD renders all screen-space gameplay information.
func (r *Renderer) DrawHUD(dst *ebiten.Image, w *core.World, best int64) {
	r.drawScorePanel(dst, w, best)
	r.drawTopRight(dst, w)
	r.drawLoadout(dst, w)
	r.drawAbilities(dst, w)
	if w.BossActive() {
		r.drawBossBar(dst, w)
	}
	r.drawAnnouncement(dst, w)
	if w.Score.Combo > 1 {
		r.drawCombo(dst, w)
	}
}

func (r *Renderer) drawScorePanel(dst *ebiten.Image, w *core.World, best int64) {
	const x, y = 24.0, 20.0
	r.Text(dst, "SCORE", x, y, 13, Fade(Dim, 0.9), true)
	score := fmt.Sprintf("%07d", w.Score.Total)
	r.GlowText(dst, score, x, y+16, 32, White, Cyan, true)
	r.Text(dst, fmt.Sprintf("BEST %07d", maxInt64(best, w.Score.Total)), x, y+58, 12, Fade(Dim, 0.85), true)
}

func (r *Renderer) drawTopRight(dst *ebiten.Image, w *core.World) {
	const right, top = 1256.0, 20.0
	r.TextRight(dst, "WAVE", right, top, 13, Fade(Dim, 0.9), true)
	wave := w.Waves.Wave
	if wave < 1 {
		wave = 1
	}
	waveText := fmt.Sprintf("%02d", wave)
	r.GlowTextRight(dst, waveText, right, top+10, 34, White, Purple, true)
	if w.BossActive() {
		return
	}
	r.TextRight(dst, fmt.Sprintf("%d HOSTILES", w.Enemies.Len()), right, top+52, 13, Fade(Red, 0.85), true)
}

func (r *Renderer) drawCombo(dst *ebiten.Image, w *core.World) {
	x, y := 24.0, 108.0
	mult := fmt.Sprintf("x%.2f", w.Score.Multiplier())
	r.Text(dst, "COMBO "+mult, x, y, 16, Fade(Amber, 0.95), true)
	frac := core.Clamp01(w.Score.ComboTimer / 4)
	vector.DrawFilledRect(dst, float32(x), float32(y+22), 150, 3, Fade(Amber, 0.18), false)
	vector.DrawFilledRect(dst, float32(x), float32(y+22), float32(150*frac), 3, Fade(Amber, 0.9), false)
}

func (r *Renderer) drawLoadout(dst *ebiten.Image, w *core.World) {
	p := w.Player
	const x, y, width, height = 24.0, 596.0, 366.0, 100.0
	r.Panel(dst, x, y, width, height, Fade(Cyan, 0.35))

	// Three stacked gauges share a label / value header line, with the bar
	// underneath, so values never collide with the bar itself.
	shieldFrac := 0.0
	if p.MaxShield > 0 {
		shieldFrac = p.Shield / p.MaxShield
	}
	rows := []struct {
		label string
		value string
		frac  float64
		clr   color.RGBA
		h     float32
	}{
		{"HULL", fmt.Sprintf("%d", int(math.Ceil(p.Health))), p.Health / p.MaxHealth, Red, 8},
		{"SHIELD", fmt.Sprintf("%d", int(math.Ceil(p.Shield))), shieldFrac, Cyan, 6},
		{"NOVA", fmt.Sprintf("%d%%", int(p.Energy/p.MaxEnergy*100)), p.Energy / p.MaxEnergy, Purple, 6},
	}
	for i, row := range rows {
		headY := y + 8 + float64(i)*26
		barX := x + 16
		barW := 198.0
		r.Text(dst, row.label, barX, headY, 10, Fade(Dim, 0.85), true)
		r.TextRight(dst, row.value, barX+barW, headY, 12, Fade(row.clr, 0.95), true)
		barY := headY + 14
		frac := core.Clamp01(row.frac)
		vector.DrawFilledRect(dst, float32(barX), float32(barY), float32(barW), float32(row.h), Fade(Ink, 0.8), false)
		vector.DrawFilledRect(dst, float32(barX), float32(barY), float32(barW*frac), float32(row.h), Fade(row.clr, 0.5), false)
		vector.DrawFilledRect(dst, float32(barX), float32(barY), float32(barW*frac), float32(row.h*0.45), Fade(row.clr, 0.9), false)
		for seg := 1; seg < 10; seg++ {
			tx := float32(barX + barW*float64(seg)/10)
			vector.StrokeLine(dst, tx, float32(barY), tx, float32(barY)+float32(row.h), 1, Fade(Ink, 0.4), false)
		}
	}

	// Weapon chips.
	for i := 0; i < 3; i++ {
		cx := x + 250 + float64(i)*36
		if !p.Unlocked[i] {
			vector.StrokeRect(dst, float32(cx), float32(y+18), 30, 30, 1, Fade(Dim, 0.35), false)
			r.TextCenter(dst, "-", cx+15, y+22, 14, Fade(Dim, 0.5), true)
			continue
		}
		active := p.Weapon == i
		border := Fade(Dim, 0.5)
		label := Fade(Dim, 0.9)
		if active {
			border = Fade(Cyan, 0.95)
			label = White
			r.DrawGlow(dst, cx+15, y+33, 34, Fade(Cyan, 0.25))
		}
		vector.DrawFilledRect(dst, float32(cx), float32(y+18), 30, 30, Fade(Ink, 0.7), false)
		vector.StrokeRect(dst, float32(cx), float32(y+18), 30, 30, 1.4, border, true)
		r.TextCenter(dst, []string{"P", "S", "L"}[i], cx+15, y+24, 15, label, true)
		// Level pips.
		for lvl := 0; lvl < 3; lvl++ {
			clr := Fade(Dim, 0.25)
			if lvl < p.WeaponLevel[i] {
				clr = Fade(Cyan, 0.9)
				if active {
					clr = Fade(White, 0.95)
				}
			}
			vector.DrawFilledCircle(dst, float32(cx+6+float64(lvl)*9), float32(y+58), 2, clr, true)
		}
	}
	r.Text(dst, p.WeaponStatus(), x+250, y+72, 13, Fade(Cyan, 0.95), true)

	if p.RapidTimer > 0 {
		r.TextRight(dst, "RAPID FIRE", x+width-16, y+72, 12, Fade(Amber, 0.9), true)
	}
}

func (r *Renderer) drawAbilities(dst *ebiten.Image, w *core.World) {
	p := w.Player
	const x, y, width, height = 958.0, 596.0, 298.0, 100.0
	r.Panel(dst, x, y, width, height, Fade(Purple, 0.3))

	dashFrac := 1 - core.Clamp01(p.DashCooldown/1.15)
	r.Text(dst, "DASH", x+16, y+10, 12, Fade(Dim, 0.9), true)
	r.TextRight(dst, "SHIFT / RMB", x+width-16, y+10, 11, Fade(Dim, 0.55), true)
	r.hudBar(dst, x+16, y+26, width-32, 6, dashFrac, Purple, "")

	if p.Energy >= p.MaxEnergy {
		pulse := 0.65 + 0.35*math.Sin(r.clock*7)
		r.GlowText(dst, "NOVA READY", x+16, y+50, 19, Fade(White, pulse), Cyan, true)
		r.TextRight(dst, "[E]", x+width-16, y+54, 13, Fade(Cyan, 0.9), true)
	} else {
		r.Text(dst, "NOVA CHARGING", x+16, y+52, 13, Fade(Dim, 0.65), true)
		r.TextRight(dst, fmt.Sprintf("%d%%", int(p.Energy/p.MaxEnergy*100)), x+width-16, y+52, 13, Fade(Purple, 0.9), true)
	}
}

func (r *Renderer) drawBossBar(dst *ebiten.Image, w *core.World) {
	frac := w.BossHealthFraction()
	const width = 560.0
	x := (1280 - width) / 2
	y := 26.0
	r.TextCenter(dst, "DREADNOUGHT", 640, y-6, 14, Fade(Red, 0.95), true)

	phase := 1
	if frac < 0.34 {
		phase = 3
	} else if frac < 0.67 {
		phase = 2
	}
	r.TextCenter(dst, fmt.Sprintf("PHASE %d", phase), 640, y+64, 11, Fade(Dim, 0.8), true)

	vector.DrawFilledRect(dst, float32(x), float32(y+16), float32(width), 12, Fade(Ink, 0.8), false)
	vector.DrawFilledRect(dst, float32(x), float32(y+16), float32(width*frac), 12, Fade(Red, 0.75), false)
	vector.DrawFilledRect(dst, float32(x), float32(y+16), float32(width*frac), 4, Fade(Magenta, 0.9), false)
	for i := 1; i < 10; i++ {
		tx := float32(x + width*float64(i)/10)
		vector.StrokeLine(dst, tx, float32(y+16), tx, float32(y+28), 1, Fade(Ink, 0.55), false)
	}
	vector.StrokeRect(dst, float32(x), float32(y+16), float32(width), 12, 1, Fade(Red, 0.6), true)
}

func (r *Renderer) drawAnnouncement(dst *ebiten.Image, w *core.World) {
	a := w.Announcement
	if a.Timer <= 0 || a.Text == "" {
		return
	}
	elapsed := a.Duration - a.Timer
	alpha := math.Min(1, elapsed/0.16)
	alpha = math.Min(alpha, a.Timer/0.45)
	if alpha <= 0 {
		return
	}
	y := 232.0 + (1-alpha)*10
	clr := Fade(White, alpha)
	glow := Fade(Cyan, alpha*0.75)
	if a.Sub != "" && (a.Text == "WARNING" || a.Text == "DREADNOUGHT" || a.Text == "SHIP DESTROYED") {
		glow = Fade(Red, alpha*0.8)
		clr = Fade(White, alpha)
	}
	r.GlowTextCenter(dst, a.Text, 640, y, 44, clr, glow, true)
	if a.Sub != "" {
		r.TextCenter(dst, a.Sub, 640, y+58, 15, Fade(Dim, alpha*0.95), false)
	}
	lineW := 120 * alpha
	vector.StrokeLine(dst, float32(640-lineW-180), float32(y+30), float32(640-lineW-90), float32(y+30), 1, Fade(glow, 0.5), true)
	vector.StrokeLine(dst, float32(640+lineW+90), float32(y+30), float32(640+lineW+180), float32(y+30), 1, Fade(glow, 0.5), true)
}

// DrawCrosshair replaces the OS cursor with a game-appropriate reticle.
func (r *Renderer) DrawCrosshair(dst *ebiten.Image, pos core.Vec2, t float64) {
	clr := Fade(Cyan, 0.75)
	r.DrawGlow(dst, pos.X, pos.Y, 18, Fade(Cyan, 0.18))
	for i := 0; i < 4; i++ {
		a := float64(i)*math.Pi/2 + t*1.2
		d := core.FromAngle(a)
		p1 := pos.Add(d.Mul(7))
		p2 := pos.Add(d.Mul(13))
		vector.StrokeLine(dst, float32(p1.X), float32(p1.Y), float32(p2.X), float32(p2.Y), 1.6, clr, true)
	}
	vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), 1.6, Fade(White, 0.9), true)
}

func (r *Renderer) hudBar(dst *ebiten.Image, x, y, w, h, frac float64, clr color.RGBA, label string) {
	frac = core.Clamp01(frac)
	if label != "" {
		r.Text(dst, label, x, y-13, 10, Fade(Dim, 0.75), true)
	}
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w), float32(h), Fade(Ink, 0.75), false)
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w*frac), float32(h), Fade(clr, 0.5), false)
	vector.DrawFilledRect(dst, float32(x), float32(y), float32(w*frac), float32(h*0.45), Fade(clr, 0.85), false)
	vector.StrokeRect(dst, float32(x), float32(y), float32(w), float32(h), 1, Fade(clr, 0.25), false)
	for i := 1; i < 10; i++ {
		tx := float32(x + w*float64(i)/10)
		vector.StrokeLine(dst, tx, float32(y), tx, float32(y+h), 1, Fade(Ink, 0.35), false)
	}
}

// GlowTextRight is right-aligned GlowText.
func (r *Renderer) GlowTextRight(dst *ebiten.Image, s string, x, y, size float64, clr, glow color.RGBA, bold bool) {
	w, _ := r.Measure(s, size, bold)
	r.GlowText(dst, s, x-w, y, size, clr, glow, bold)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
