package render

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hesamkharazmi/voidstrike/internal/core"
)

// DrawWorld composes the playfield into the offscreen layer.
func (r *Renderer) DrawWorld(w *core.World) {
	l := r.scene
	r.DrawBackground(l)

	ox, oy := 0.0, 0.0
	if w.Shake > 0 {
		ox = math.Sin(w.Time*97) * w.Shake * 0.45
		oy = math.Cos(w.Time*113) * w.Shake * 0.32
	}
	shift := core.V(ox, oy)

	for _, p := range w.Powerups.Live() {
		if p.Active {
			r.drawPowerup(l, p, shift)
		}
	}

	for _, b := range w.Bullets.Live() {
		if !b.Active || b.Team != core.TeamEnemy {
			continue
		}
		r.drawBullet(l, b, shift, w.Time)
	}

	for _, e := range w.Enemies.Live() {
		if e.Active {
			r.drawEnemy(l, e, shift, w)
		}
	}

	if !w.Over {
		r.drawPlayer(l, w.Player, shift, w)
	}
	for _, b := range w.Bullets.Live() {
		if !b.Active || b.Team != core.TeamPlayer {
			continue
		}
		r.drawBullet(l, b, shift, w.Time)
	}
	for _, p := range w.Particles.Live() {
		if p.Active {
			r.drawParticle(l, p, shift)
		}
	}
}

// PresentBlit copies the composed layer to the screen with shake and overlays.
func (r *Renderer) PresentBlit(screen *ebiten.Image, w *core.World) {
	op := &ebiten.DrawImageOptions{}
	if w.Shake > 0 {
		op.GeoM.Translate(math.Sin(w.Time*97)*w.Shake*0.5, math.Cos(w.Time*113)*w.Shake*0.34)
	}
	screen.DrawImage(r.scene, op)
	r.DrawVignette(screen)

	if w.Over {
		vector.DrawFilledRect(screen, 0, 0, 1280, 720, Fade(Red, 0.05), false)
	}
	if w.Player.HitFlash > 0 {
		vector.DrawFilledRect(screen, 0, 0, 1280, 720, Fade(Red, 0.16*w.Player.HitFlash), false)
	}
	health := w.Player.Health / w.Player.MaxHealth
	if !w.Over && health < 0.3 {
		pulse := 0.5 + 0.5*math.Sin(w.Time*6)
		vector.DrawFilledRect(screen, 0, 0, 1280, 720, Fade(Red, 0.04+0.05*pulse*(1-health/0.3)), false)
	}
}

func (r *Renderer) drawPlayer(dst *ebiten.Image, p *core.Player, shift core.Vec2, w *core.World) {
	pos := p.Pos.Add(shift)
	alpha := 1.0
	if p.Invuln > 0 && p.DashTimer <= 0 {
		alpha = 0.45 + 0.4*math.Abs(math.Sin(w.Time*32))
	}
	if p.DashTimer > 0 {
		alpha = 0.7
	}

	// Engine flame and glow.
	back := core.FromAngle(p.AimAngle + math.Pi)
	flame := 16 + 14*p.Thruster + 6*math.Sin(w.Time*38)
	tip := pos.Add(back.Mul(flame + 16))
	r.DrawGlow(dst, tip.X, tip.Y, 22+p.Thruster*12, Fade(Cyan, 0.35*alpha))
	flamePts := []core.Vec2{
		{0, 5}, {-flame, 0}, {0, -5},
	}
	r.poly(dst, pos.Add(back.Mul(12)), p.AimAngle, flamePts, Fade(Amber, 0.5*alpha), Fade(Cyan, 0.5*alpha), 1.4)

	hull := []core.Vec2{
		{24, 0}, {6, 7}, {-10, 20}, {-16, 11}, {-10, 4},
		{-13, 0}, {-10, -4}, {-16, -11}, {-10, -20}, {6, -7},
	}
	r.poly(dst, pos, p.AimAngle, hull, Fade(Cyan, 0.16*alpha), Fade(Cyan, 0.95*alpha), 2.0)

	cockpit := []core.Vec2{{13, 0}, {3, 4}, {3, -4}}
	r.poly(dst, pos, p.AimAngle, cockpit, Fade(Purple, 0.75*alpha), Fade(White, 0.8*alpha), 1.2)
	r.DrawGlow(dst, pos.X, pos.Y, 30, Fade(Cyan, 0.13*alpha))

	// Wing tips.
	side := core.FromAngle(p.AimAngle + math.Pi/2)
	for _, sign := range []float64{-1, 1} {
		tipPos := pos.Add(side.Mul(14 * sign)).Add(back.Mul(6))
		vector.DrawFilledCircle(dst, float32(tipPos.X), float32(tipPos.Y), 2.2, Fade(Cyan, 0.9*alpha), true)
	}

	// Shield bubble.
	if p.Shield > 0 {
		frac := p.Shield / p.MaxShield
		radius := 31.0 + 1.6*math.Sin(w.Time*3.4)
		vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), float32(radius), 1.6, Fade(Cyan, 0.18+0.18*frac), true)
		for i := 0; i < 3; i++ {
			angle := w.Time*1.6 + float64(i)*2.09
			d := core.FromAngle(angle).Mul(radius)
			dot := pos.Add(d)
			r.DrawGlow(dst, dot.X, dot.Y, 7, Fade(Cyan, 0.35*frac))
		}
	}

	// Dash readiness arc under the ship.
	ready := 1 - p.DashCooldown/1.15
	if ready < 1 {
		start := float32(-math.Pi/2 + 0.6)
		sweep := float32(1.9 * ready)
		path := &vector.Path{}
		path.Arc(float32(pos.X), float32(pos.Y), 36, start, start+sweep, vector.Clockwise)
		vector.StrokePath(dst, path, &vector.StrokeOptions{Width: 2.4, LineCap: vector.LineCapRound},
			&vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(Fade(Purple, 0.7))})
	}

	// Aim reticle ahead of the nose.
	reticle := pos.Add(core.FromAngle(p.AimAngle).Mul(92))
	r.drawReticle(dst, reticle, p.AimAngle, w.Time)
}

func (r *Renderer) drawReticle(dst *ebiten.Image, pos core.Vec2, angle, t float64) {
	clr := Fade(Cyan, 0.45)
	for i := 0; i < 4; i++ {
		a := t*0.8 + float64(i)*math.Pi/2
		d := core.FromAngle(a).Mul(8)
		p1 := pos.Add(d.Mul(0.65))
		p2 := pos.Add(d)
		vector.StrokeLine(dst, float32(p1.X), float32(p1.Y), float32(p2.X), float32(p2.Y), 1.4, clr, true)
	}
	vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), 1.4, Fade(White, 0.7), true)
}

func (r *Renderer) drawEnemy(dst *ebiten.Image, e *core.Enemy, shift core.Vec2, w *core.World) {
	pos := e.Pos.Add(shift)
	flash := e.Flash
	invuln := e.Invuln > 0 && math.Mod(w.Time*18, 2) < 1

	switch e.Type {
	case core.EnemyDrone:
		r.drawDrone(dst, pos, e.Angle, w.Time+e.Seed, flash, invuln)
	case core.EnemyWeaver:
		r.drawWeaver(dst, pos, e.Angle, w.Time+e.Seed, flash, invuln)
	case core.EnemyCharger:
		r.drawCharger(dst, pos, e, w, flash, invuln)
	case core.EnemySentinel:
		r.drawSentinel(dst, pos, e.Angle, w.Time+e.Seed, flash, invuln)
	case core.EnemyBoss:
		r.drawBoss(dst, pos, e, w, invuln)
	}
}

func (r *Renderer) drawDrone(dst *ebiten.Image, pos core.Vec2, angle, t, flash float64, invuln bool) {
	alpha := 1.0
	if invuln {
		alpha = 0.35
	}
	pulse := 0.6 + 0.4*math.Sin(t*4)
	r.DrawGlow(dst, pos.X, pos.Y, 34, Fade(Red, 0.22*pulse*alpha))
	hull := []core.Vec2{{0, -18}, {15, 0}, {0, 18}, {-15, 0}}
	r.poly(dst, pos, angle, hull, Fade(Red, 0.18*alpha), Fade(Red, 0.9*alpha), 2)
	inner := []core.Vec2{{0, -8}, {7, 0}, {0, 8}, {-7, 0}}
	r.poly(dst, pos, angle, inner, Fade(Magenta, 0.5*alpha), Fade(White, 0.5*alpha), 1)
	if flash > 0 {
		r.poly(dst, pos, angle, hull, Fade(White, 0.55*flash), Fade(White, 0.8*flash), 2)
	}
}

func (r *Renderer) drawWeaver(dst *ebiten.Image, pos core.Vec2, angle, t, flash float64, invuln bool) {
	alpha := 1.0
	if invuln {
		alpha = 0.35
	}
	r.DrawGlow(dst, pos.X, pos.Y, 42, Fade(Purple, 0.24*alpha))
	hex := []core.Vec2{{22, 0}, {11, 18}, {-11, 18}, {-22, 0}, {-11, -18}, {11, -18}}
	r.poly(dst, pos, angle, hex, Fade(Purple, 0.22*alpha), Fade(Purple, 0.95*alpha), 2)
	for _, sign := range []float64{-1, 1} {
		side := core.V(0, 24*sign).Rotate(angle)
		prong := []core.Vec2{{0, 0}, {-10 * sign, 8 * sign}, {10 * sign, 8 * sign}}
		r.poly(dst, pos.Add(side), angle, prong, Fade(Purple, 0.25*alpha), Fade(Cyan, 0.6*alpha), 1.2)
	}
	ring := 10 + 2*math.Sin(t*3)
	vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), float32(ring), 1.2, Fade(Cyan, 0.5*alpha), true)
	if flash > 0 {
		r.poly(dst, pos, angle, hex, Fade(White, 0.5*flash), Fade(White, 0.8*flash), 2)
	}
}

func (r *Renderer) drawCharger(dst *ebiten.Image, pos core.Vec2, e *core.Enemy, w *core.World, flash float64, invuln bool) {
	alpha := 1.0
	if invuln {
		alpha = 0.4
	}
	charge := e.Flash
	if e.State == core.EnemyWindup {
		charge = math.Max(charge, 0.5)
		// Telegraph line toward the player.
		to := w.Player.Pos.Sub(e.Pos).Norm().Mul(300)
		end := pos.Add(to)
		vector.StrokeLine(dst, float32(pos.X), float32(pos.Y), float32(end.X), float32(end.Y), 1, Fade(Red, 0.18), true)
	}
	r.DrawGlow(dst, pos.X, pos.Y, 40+30*charge, Fade(Red, (0.2+0.4*charge)*alpha))
	dart := []core.Vec2{{22, 0}, {-4, 11}, {-16, 5}, {-10, 0}, {-16, -5}, {-4, -11}}
	fill := Fade(Red, 0.25*alpha)
	stroke := Fade(Red, 0.95*alpha)
	if charge > 0 {
		fill = Fade(Amber, 0.35*alpha)
		stroke = Fade(Amber, alpha)
	}
	r.poly(dst, pos, e.Angle, dart, fill, stroke, 2)
	if e.State == core.EnemyDashing {
		for i := 1; i <= 3; i++ {
			old := pos.Sub(e.Vel.Norm().Mul(float64(i) * 12))
			vector.DrawFilledCircle(dst, float32(old.X), float32(old.Y), 3.5-float32(i)*0.7, Fade(Red, 0.3-float64(i)*0.07), true)
		}
	}
	_ = flash
}

func (r *Renderer) drawSentinel(dst *ebiten.Image, pos core.Vec2, angle, t, flash float64, invuln bool) {
	alpha := 1.0
	if invuln {
		alpha = 0.35
	}
	r.DrawGlow(dst, pos.X, pos.Y, 52, Fade(Amber, 0.2*alpha))
	oct := make([]core.Vec2, 8)
	for i := range oct {
		a := float64(i)/8*2*math.Pi + angle
		oct[i] = core.FromAngle(a).Mul(26)
	}
	r.poly(dst, pos, 0, oct, Fade(Red, 0.16*alpha), Fade(Amber, 0.9*alpha), 2)
	inner := []core.Vec2{{0, -10}, {10, 0}, {0, 10}, {-10, 0}}
	r.poly(dst, pos, -angle*1.4, inner, Fade(Amber, 0.45*alpha), Fade(White, 0.55*alpha), 1.2)
	for i := 0; i < 4; i++ {
		a := angle + float64(i)*math.Pi/2
		dir := core.FromAngle(a)
		start := pos.Add(dir.Mul(20))
		end := pos.Add(dir.Mul(31))
		vector.StrokeLine(dst, float32(start.X), float32(start.Y), float32(end.X), float32(end.Y), 3, Fade(Red, 0.8*alpha), true)
	}
	_ = t
	_ = flash
}

func (r *Renderer) drawBoss(dst *ebiten.Image, pos core.Vec2, e *core.Enemy, w *core.World, invuln bool) {
	alpha := 1.0
	if invuln {
		alpha = 0.55 + 0.3*math.Sin(w.Time*24)
	}
	coreColor := Cyan
	switch e.BossPhase {
	case 2:
		coreColor = Amber
	case 3:
		coreColor = Red
	}
	r.DrawGlow(dst, pos.X, pos.Y, 150, Fade(coreColor, 0.22*alpha))
	r.DrawGlow(dst, pos.X, pos.Y, 70, Fade(coreColor, 0.35*alpha))

	// Outer rotating arcs.
	path := &vector.Path{}
	for arm := 0; arm < 3; arm++ {
		start := w.Time*0.55 + float64(arm)*2*math.Pi/3
		path.Arc(float32(pos.X), float32(pos.Y), 92, float32(start), float32(start+0.9), vector.Clockwise)
	}
	vector.StrokePath(dst, path, &vector.StrokeOptions{Width: 3, LineCap: vector.LineCapRound},
		&vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(Fade(coreColor, 0.85*alpha))})

	hull := make([]core.Vec2, 6)
	for i := range hull {
		a := float64(i)/6*2*math.Pi + w.Time*0.12
		hull[i] = core.FromAngle(a).Mul(74)
	}
	r.poly(dst, pos, 0, hull, Fade(Red, 0.12*alpha), Fade(Red, 0.8*alpha), 2.5)

	inner := make([]core.Vec2, 6)
	for i := range inner {
		a := -float64(i)/6*2*math.Pi - w.Time*0.4
		inner[i] = core.FromAngle(a).Mul(45)
	}
	r.poly(dst, pos, 0, inner, Fade(Purple, 0.25*alpha), Fade(Purple, 0.85*alpha), 2)

	// Side pods.
	for _, sign := range []float64{-1, 1} {
		pod := pos.Add(core.V(84*sign, 8))
		podPts := []core.Vec2{{14, 0}, {0, 14}, {-14, 0}, {0, -14}}
		r.poly(dst, pod, w.Time*sign*0.4, podPts, Fade(Red, 0.2*alpha), Fade(Amber, 0.7*alpha), 1.5)
	}
	// Core.
	pulse := 16 + 4*math.Sin(w.Time*5)
	r.DrawGlow(dst, pos.X, pos.Y, 44, Fade(coreColor, 0.7*alpha))
	vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), float32(pulse), Fade(White, 0.9*alpha), true)
	vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), float32(pulse+6), 2, Fade(coreColor, alpha), true)
}

func (r *Renderer) drawBullet(dst *ebiten.Image, b *core.Bullet, shift core.Vec2, t float64) {
	pos := b.Pos.Add(shift)
	clr := Cyan
	trail := 16.0
	width := 3.2
	switch b.Kind {
	case core.BulletSpread:
		clr = Amber
		trail = 10
	case core.BulletLance:
		clr = Purple
		trail = 34
		width = 4.4
	case core.BulletEnemy:
		clr = Red
		trail = 10
		width = 3.4
	case core.BulletBoss:
		clr = Magenta
		trail = 14
		width = 4
	}
	if b.Team == core.TeamEnemy {
		pulse := 0.75 + 0.25*math.Sin(t*12+float64(b.ID))
		dir := b.Vel.Norm()
		tail := pos.Sub(dir.Mul(trail * 1.4))
		vector.StrokeLine(dst, float32(tail.X), float32(tail.Y), float32(pos.X), float32(pos.Y), 2, Fade(clr, 0.35), true)
		r.DrawGlow(dst, pos.X, pos.Y, b.Radius*5.2, Fade(clr, 0.55*pulse))
		vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), float32(b.Radius*0.85), Fade(White, 0.9), true)
		vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), float32(b.Radius*1.45), 1.6, Fade(clr, 0.95), true)
		return
	}
	dir := b.Vel.Norm()
	tail := pos.Sub(dir.Mul(trail))
	vector.StrokeLine(dst, float32(tail.X), float32(tail.Y), float32(pos.X), float32(pos.Y), float32(width), Fade(clr, 0.55), true)
	r.DrawGlow(dst, pos.X, pos.Y, b.Radius*4, Fade(clr, 0.5))
	vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), float32(b.Radius*0.65), Fade(White, 0.95), true)
}

func (r *Renderer) drawParticle(dst *ebiten.Image, p *core.Particle, shift core.Vec2) {
	pos := p.Pos.Add(shift)
	frac := core.Clamp01(p.Life / p.MaxLife)
	switch p.Kind {
	case core.ParticleSpark:
		r.DrawGlow(dst, pos.X, pos.Y, p.Size*4.5, HueColor(p.Hue, 0.5*frac))
		vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), float32(p.Size*0.7), Fade(White, frac*0.9), true)
	case core.ParticleSmoke:
		r.DrawGlow(dst, pos.X, pos.Y, p.Size*2.4, HueColor(p.Hue, 0.16*frac))
	case core.ParticleRing:
		vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), float32(p.Size), 2.2, HueColor(p.Hue, 0.7*frac), true)
		vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), float32(p.Size*0.92), 1, HueColor(p.Hue, 0.35*frac), true)
	case core.ParticleText:
		r.TextCenter(dst, p.Text, pos.X, pos.Y, p.Size, HueColor(p.Hue, frac), true)
	case core.ParticleStreak:
		tail := pos.Sub(p.Vel.Mul(0.03))
		vector.StrokeLine(dst, float32(tail.X), float32(tail.Y), float32(pos.X), float32(pos.Y), float32(p.Size), HueColor(p.Hue, 0.8*frac), true)
	}
}

func (r *Renderer) drawPowerup(dst *ebiten.Image, p *core.Powerup, shift core.Vec2) {
	pos := p.Pos.Add(shift)
	pos.Y += math.Sin(p.Bob) * 4
	clr := PowerupColor(p.Type)
	blink := 1.0
	if p.Life < 3 {
		blink = 0.4 + 0.6*math.Abs(math.Sin(p.Life*9))
	}
	r.DrawGlow(dst, pos.X, pos.Y, 38, Fade(clr, 0.35*blink))
	diamond := []core.Vec2{{0, -15}, {15, 0}, {0, 15}, {-15, 0}}
	r.poly(dst, pos, p.Spin, diamond, Fade(clr, 0.18*blink), Fade(clr, 0.95*blink), 2)
	vector.DrawFilledCircle(dst, float32(pos.X), float32(pos.Y), 3, Fade(White, blink), true)

	switch p.Type {
	case core.PowerRepair:
		vector.StrokeLine(dst, float32(pos.X-6), float32(pos.Y), float32(pos.X+6), float32(pos.Y), 2.4, Fade(Green, blink), true)
		vector.StrokeLine(dst, float32(pos.X), float32(pos.Y-6), float32(pos.X), float32(pos.Y+6), 2.4, Fade(Green, blink), true)
	case core.PowerShield:
		vector.StrokeCircle(dst, float32(pos.X), float32(pos.Y), 6, 1.6, Fade(Cyan, blink), true)
	case core.PowerWeapon:
		vector.StrokeLine(dst, float32(pos.X-6), float32(pos.Y+3), float32(pos.X), float32(pos.Y-5), 2, Fade(Purple, blink), true)
		vector.StrokeLine(dst, float32(pos.X), float32(pos.Y-5), float32(pos.X+6), float32(pos.Y+3), 2, Fade(Purple, blink), true)
	case core.PowerEnergy:
		path := &vector.Path{}
		path.MoveTo(float32(pos.X+2), float32(pos.Y-7))
		path.LineTo(float32(pos.X-5), float32(pos.Y+1))
		path.LineTo(float32(pos.X), float32(pos.Y+1))
		path.LineTo(float32(pos.X-2), float32(pos.Y+7))
		vector.StrokePath(dst, path, &vector.StrokeOptions{Width: 2, LineJoin: vector.LineJoinRound},
			&vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(Fade(Amber, blink))})
	case core.PowerOverdrive:
		star := []core.Vec2{{0, -8}, {2.4, -2.4}, {8, -2.4}, {3.8, 1.6}, {5.4, 7}, {0, 3.4}, {-5.4, 7}, {-3.8, 1.6}, {-8, -2.4}, {-2.4, -2.4}}
		r.poly(dst, pos, 0, star, Fade(Magenta, 0.5*blink), Fade(Magenta, blink), 1)
	}
}

// PowerupColor returns the palette color for a collectible.
func PowerupColor(t core.PowerupType) color.RGBA {
	switch t {
	case core.PowerRepair:
		return Green
	case core.PowerShield:
		return Cyan
	case core.PowerWeapon:
		return Purple
	case core.PowerEnergy:
		return Amber
	case core.PowerOverdrive:
		return Magenta
	default:
		return White
	}
}

func (r *Renderer) poly(dst *ebiten.Image, center core.Vec2, angle float64, pts []core.Vec2, fill, stroke color.RGBA, width float32) {
	path := &vector.Path{}
	for i, p := range pts {
		q := p.Rotate(angle).Add(center)
		if i == 0 {
			path.MoveTo(float32(q.X), float32(q.Y))
		} else {
			path.LineTo(float32(q.X), float32(q.Y))
		}
	}
	path.Close()
	if fill.A > 0 {
		vector.FillPath(dst, path, nil, &vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(fill)})
	}
	if stroke.A > 0 && width > 0 {
		vector.StrokePath(dst, path, &vector.StrokeOptions{Width: width, LineJoin: vector.LineJoinRound},
			&vector.DrawPathOptions{AntiAlias: true, ColorScale: colorScale(stroke)})
	}
}

func colorScale(clr color.Color) ebiten.ColorScale {
	var scale ebiten.ColorScale
	scale.ScaleWithColor(clr)
	return scale
}
