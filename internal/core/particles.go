package core

import (
	"math"
	"strconv"
)

// maxParticles protects frame time on low-end machines and keeps visual
// density readable during very large chain explosions.
const maxParticles = 2400

func (w *World) spawnParticle() *Particle {
	if w.Particles.Len() >= maxParticles {
		return nil
	}
	p := w.Particles.Spawn()
	p.Active = true
	return p
}

// SpawnExplosion emits a compact burst of sparks, smoke and a shock ring.
func (w *World) SpawnExplosion(pos Vec2, scale float64, hue int) {
	sparks := int(10 + 16*scale)
	for i := 0; i < sparks; i++ {
		p := w.spawnParticle()
		if p == nil {
			return
		}
		angle := w.RNG.Float64() * 2 * math.Pi
		speed := (60 + w.RNG.Float64()*340) * scale
		p.Pos = pos
		p.Vel = FromAngle(angle).Mul(speed)
		p.Life = 0.25 + w.RNG.Float64()*0.55
		p.MaxLife = p.Life
		p.Size = 1.4 + w.RNG.Float64()*2.6*scale
		p.Drag = 2.6
		p.Kind = ParticleSpark
		p.Hue = hue
	}
	for i := 0; i < int(4+5*scale); i++ {
		p := w.spawnParticle()
		if p == nil {
			return
		}
		p.Pos = pos.Add(V(w.RNG.Float64()*30-15, w.RNG.Float64()*30-15))
		p.Vel = V(w.RNG.Float64()*50-25, w.RNG.Float64()*50-25)
		p.Life = 0.5 + w.RNG.Float64()*0.7
		p.MaxLife = p.Life
		p.Size = 10 + w.RNG.Float64()*22*scale
		p.Grow = 30
		p.Drag = 1.4
		p.Kind = ParticleSmoke
		p.Hue = hue
	}
	w.SpawnRing(pos, 10, 170*scale, 0.35, hue)
	if scale >= 3 {
		w.SpawnRing(pos, 24, 110*scale, 0.6, hue)
	}
}

// SpawnBigExplosion is the boss-death variant with layered rings.
func (w *World) SpawnBigExplosion(pos Vec2, scale float64) {
	w.SpawnExplosion(pos, scale, 5)
	for i := 0; i < 5; i++ {
		w.SpawnRing(pos, float64(i)*18, 210+float64(i)*30, 0.8+float64(i)*0.15, i%3)
	}
}

// SpawnHitSpark emits a small directional spray where a bullet connected.
func (w *World) SpawnHitSpark(at, toward Vec2, hue int) {
	dir := at.Sub(toward).Norm()
	if dir.LenSq() == 0 {
		dir = V(1, 0)
	}
	for i := 0; i < 4; i++ {
		p := w.spawnParticle()
		if p == nil {
			return
		}
		p.Pos = at
		p.Vel = dir.Rotate((w.RNG.Float64() - 0.5) * 1.6).Mul(120 + w.RNG.Float64()*190)
		p.Life = 0.12 + w.RNG.Float64()*0.18
		p.MaxLife = p.Life
		p.Size = 1.5 + w.RNG.Float64()*1.8
		p.Drag = 5
		p.Kind = ParticleSpark
		p.Hue = hue
	}
}

// SpawnMuzzle adds a muzzle flash and a few forward sparks.
func (w *World) SpawnMuzzle(pos, dir Vec2, weapon int) {
	p := w.spawnParticle()
	if p != nil {
		p.Pos = pos
		p.Life = 0.08
		p.MaxLife = 0.08
		p.Size = 9
		p.Grow = 50
		p.Kind = ParticleRing
		p.Hue = weapon
	}
	for i := 0; i < 3; i++ {
		spark := w.spawnParticle()
		if spark == nil {
			return
		}
		spark.Pos = pos
		spark.Vel = dir.Rotate((w.RNG.Float64() - 0.5) * 0.5).Mul(240 + w.RNG.Float64()*160)
		spark.Life = 0.14
		spark.MaxLife = 0.14
		spark.Size = 2
		spark.Drag = 3
		spark.Kind = ParticleStreak
		spark.Hue = weapon
	}
}

// SpawnTrail leaves a fading streak behind the ship.
func (w *World) SpawnTrail(pos, vel Vec2, hue int) {
	p := w.spawnParticle()
	if p == nil {
		return
	}
	p.Pos = pos.Add(V(w.RNG.Float64()*6-3, w.RNG.Float64()*6-3))
	p.Vel = vel.Mul(-0.08)
	p.Life = 0.28
	p.MaxLife = 0.28
	p.Size = 6
	p.Grow = -4
	p.Kind = ParticleSmoke
	p.Hue = hue
}

// SpawnRing creates an expanding shockwave ring.
func (w *World) SpawnRing(pos Vec2, radius, grow, life float64, hue int) {
	p := w.spawnParticle()
	if p == nil {
		return
	}
	p.Pos = pos
	p.Size = radius
	p.Grow = grow
	p.Life = life
	p.MaxLife = life
	p.Kind = ParticleRing
	p.Hue = hue
}

// SpawnShieldBreak is the cyan shatter effect when shields collapse.
func (w *World) SpawnShieldBreak(pos Vec2) {
	for i := 0; i < 18; i++ {
		p := w.spawnParticle()
		if p == nil {
			return
		}
		angle := float64(i) / 18 * 2 * math.Pi
		p.Pos = pos
		p.Vel = FromAngle(angle).Mul(130 + w.RNG.Float64()*90)
		p.Life = 0.45
		p.MaxLife = 0.45
		p.Size = 3
		p.Drag = 3
		p.Kind = ParticleSpark
		p.Hue = 0
	}
	w.SpawnRing(pos, 26, 240, 0.4, 0)
}

// SpawnDamage shows a floating damage number over the player.
func (w *World) SpawnDamage(pos Vec2, amount float64) {
	w.SpawnFloatText(pos.Add(V(0, -26)), "-"+strconv.Itoa(int(math.Ceil(amount))), 4)
}

// SpawnNova is the full-screen energy discharge effect.
func (w *World) SpawnNova(pos Vec2, radius float64) {
	w.SpawnRing(pos, 20, radius*2.2, 0.55, 1)
	w.SpawnRing(pos, 60, radius*1.6, 0.8, 0)
	for i := 0; i < 60; i++ {
		p := w.spawnParticle()
		if p == nil {
			return
		}
		angle := w.RNG.Float64() * 2 * math.Pi
		p.Pos = pos
		p.Vel = FromAngle(angle).Mul(240 + w.RNG.Float64()*520)
		p.Life = 0.5 + w.RNG.Float64()*0.4
		p.MaxLife = p.Life
		p.Size = 2.4 + w.RNG.Float64()*2.4
		p.Drag = 1.8
		p.Kind = ParticleStreak
		p.Hue = 1
	}
}

// SpawnPickup emits a friendly collection flash.
func (w *World) SpawnPickup(pos Vec2, hue int) {
	w.SpawnRing(pos, 8, 120, 0.35, hue)
	for i := 0; i < 10; i++ {
		p := w.spawnParticle()
		if p == nil {
			return
		}
		p.Pos = pos
		p.Vel = FromAngle(w.RNG.Float64() * 2 * math.Pi).Mul(70 + w.RNG.Float64()*130)
		p.Life = 0.3 + w.RNG.Float64()*0.2
		p.MaxLife = p.Life
		p.Size = 2
		p.Drag = 4
		p.Kind = ParticleSpark
		p.Hue = hue
	}
}

// SpawnFloatText creates a rising score or status label.
func (w *World) SpawnFloatText(pos Vec2, label string, hue int) {
	p := w.spawnParticle()
	if p == nil {
		return
	}
	p.Pos = pos
	p.Vel = V(0, -46)
	p.Life = 0.9
	p.MaxLife = 0.9
	p.Size = 16
	p.Kind = ParticleText
	p.Hue = hue
	p.Text = label
}

func (w *World) updateParticles(dt float64) {
	for _, p := range w.Particles.Live() {
		if !p.Active {
			continue
		}
		p.Life -= dt
		if p.Life <= 0 {
			p.Active = false
			continue
		}
		p.Pos = p.Pos.Add(p.Vel.Mul(dt))
		if p.Kind == ParticleRing {
			p.Size += p.Grow * dt
			p.Grow *= math.Exp(-2.2 * dt)
		} else {
			if p.Drag > 0 {
				p.Vel = p.Vel.Mul(math.Exp(-p.Drag * dt))
			}
			p.Size += p.Grow * dt
			if p.Size < 0.3 {
				p.Size = 0.3
			}
		}
	}
	w.Particles.Compact(func(p *Particle) bool { return p.Active })
}
