package core

import "math"

// updateBoss drives the three-phase capital ship fight.
func (w *World) updateBoss(b *Enemy, dt float64) {
	if b.State == EnemyEntering {
		moveToward(b, b.Target, 150, dt)
		b.Angle = math.Sin(b.Age*0.7) * 0.08
		if b.Pos.Dist(b.Target) < 14 || b.StateTime > 6 {
			b.setState(EnemyCombat)
			b.Invuln = 0.5
			w.Announce("DREADNOUGHT", "destroy the core", 2)
		}
		return
	}

	// Hover movement, independent of the attack cadence.
	desired := V(ScreenWidth/2+math.Sin(b.Age*0.52)*270, 172+math.Sin(b.Age*1.3)*22)
	b.Pos = b.Pos.Lerp(desired, 1-math.Exp(-2.3*dt))
	b.Angle = math.Sin(b.Age*0.7) * 0.1

	frac := b.Health / b.MaxHealth
	phase := 1
	if frac < 0.34 {
		phase = 3
	} else if frac < 0.67 {
		phase = 2
	}
	if phase != b.BossPhase {
		b.BossPhase = phase
		b.Invuln = 1.0
		b.PatternTimer = 0
		b.SummonTimer = 0
		w.AddShake(16)
		w.SpawnBigExplosion(b.Pos, 1.6)
		w.Emit(EventBigExplosion, b.Pos, 1)
		w.Announce("CORE EXPOSED", "phase "+itoa(phase), 1.4)
		w.clearEnemyBullets()
	}

	b.FireTimer -= dt
	b.PatternTimer -= dt
	b.SummonTimer -= dt

	switch phase {
	case 1:
		if b.FireTimer <= 0 {
			b.FireTimer = 1.55
			dir := w.Player.Pos.Sub(b.Pos).Norm()
			w.Fan(b.Pos, dir, 5, 0.55, 265, 12, 6)
			w.Emit(EventEnemyShoot, b.Pos, 1)
		}
		if b.SummonTimer <= 0 && w.Enemies.Len() < 12 {
			b.SummonTimer = 6.5
			w.summonDrones(b, 2)
		}
	case 2:
		if b.PatternTimer <= 0 {
			b.PatternTimer = 0.13
			b.PatternAngle += 0.38
			w.SpawnEnemyBullet(b.Pos, FromAngle(b.PatternAngle).Mul(215), 10, 5.5, BulletBoss)
			w.SpawnEnemyBullet(b.Pos, FromAngle(b.PatternAngle+math.Pi).Mul(215), 10, 5.5, BulletBoss)
		}
		if b.FireTimer <= 0 {
			b.FireTimer = 2.1
			dir := w.Player.Pos.Sub(b.Pos).Norm()
			w.Fan(b.Pos, dir, 3, 0.3, 340, 12, 6)
		}
		if b.SummonTimer <= 0 && w.Enemies.Len() < 10 {
			b.SummonTimer = 8
			w.summonDrones(b, 2)
		}
	case 3:
		if b.PatternTimer <= 0 {
			b.PatternTimer = 0.09
			b.PatternAngle += 0.46
			for arm := 0; arm < 3; arm++ {
				angle := b.PatternAngle + float64(arm)*2*math.Pi/3
				w.SpawnEnemyBullet(b.Pos, FromAngle(angle).Mul(245), 10, 5.5, BulletBoss)
			}
		}
		if b.FireTimer <= 0 {
			b.FireTimer = 1.35
			dir := w.Player.Pos.Sub(b.Pos).Norm()
			w.Fan(b.Pos, dir, 7, 0.75, 300, 11, 6)
			w.RadialBurst(b.Pos, 10, 180, 9, 5, b.Age)
		}
	}
}

func (w *World) summonDrones(b *Enemy, count int) {
	for i := 0; i < count; i++ {
		side := -1.0
		if i%2 == 1 {
			side = 1
		}
		pos := V(ScreenWidth/2+side*320, -30)
		target := V(ScreenWidth/2+side*220, 300+float64(i)*40)
		e := SpawnEnemy(w, EnemyDrone, pos, target, w.Waves.Scale)
		e.Anchor = target
	}
}

func (w *World) clearEnemyBullets() {
	for _, b := range w.Bullets.Live() {
		if b.Active && b.Team == TeamEnemy {
			b.Active = false
			w.SpawnHitSpark(b.Pos, b.Pos.Add(V(0, 1)), 4)
		}
	}
}

// BossHealthFraction returns boss HP in [0,1], or 0 when no boss is present.
func (w *World) BossHealthFraction() float64 {
	for _, e := range w.Enemies.Live() {
		if e.Active && e.IsBoss() {
			if e.MaxHealth <= 0 {
				return 0
			}
			return Clamp01(e.Health / e.MaxHealth)
		}
	}
	return 0
}

// BossActive reports whether a boss is alive.
func (w *World) BossActive() bool {
	for _, e := range w.Enemies.Live() {
		if e.Active && e.IsBoss() {
			return true
		}
	}
	return false
}
