package core

import "math"

// SpawnPlayerBullet adds a friendly projectile to the world.
func (w *World) SpawnPlayerBullet(pos, vel Vec2, damage float64, kind BulletKind, pierce int) *Bullet {
	b := w.Bullets.Spawn()
	w.BulletSeq++
	b.ID = w.BulletSeq
	b.Pos = pos
	b.Vel = vel
	b.Damage = damage
	b.Kind = kind
	b.Team = TeamPlayer
	b.Pierce = pierce
	b.Active = true
	b.MaxLife = 1.6
	switch kind {
	case BulletSpread:
		b.Radius = 4.5
		b.MaxLife = 0.95
		b.Hue = 3
	case BulletLance:
		b.Radius = 5
		b.MaxLife = 1.1
		b.Hue = 1
	default:
		b.Radius = 5.5
		b.Hue = 0
	}
	b.Life = b.MaxLife
	w.Stats.Shots++
	return b
}

// SpawnEnemyBullet adds a hostile projectile.
func (w *World) SpawnEnemyBullet(pos, vel Vec2, damage, radius float64, kind BulletKind) *Bullet {
	b := w.Bullets.Spawn()
	w.BulletSeq++
	b.ID = w.BulletSeq
	b.Pos = pos
	b.Vel = vel
	b.Damage = damage
	b.Kind = kind
	b.Team = TeamEnemy
	b.Radius = radius
	b.MaxLife = 4.2
	b.Life = b.MaxLife
	b.Active = true
	b.Hue = 4
	if kind == BulletBoss {
		b.Hue = 5
	}
	return b
}

// AimedShot fires a single shot from pos toward target.
func (w *World) AimedShot(pos, target Vec2, speed, damage, radius float64) {
	dir := target.Sub(pos)
	if dir.LenSq() < 1 {
		dir = V(0, 1)
	}
	w.SpawnEnemyBullet(pos, dir.Norm().Mul(speed), damage, radius, BulletEnemy)
}

// RadialBurst fires count shots evenly around a circle.
func (w *World) RadialBurst(pos Vec2, count int, speed, damage, radius, offset float64) {
	for i := 0; i < count; i++ {
		angle := offset + float64(i)*2*math.Pi/float64(count)
		w.SpawnEnemyBullet(pos, FromAngle(angle).Mul(speed), damage, radius, BulletEnemy)
	}
}

// Fan fires count shots across an arc centred on dir.
func (w *World) Fan(pos Vec2, dir Vec2, count int, spread, speed, damage, radius float64) {
	for i := 0; i < count; i++ {
		t := 0.0
		if count > 1 {
			t = float64(i)/float64(count-1) - 0.5
		}
		w.SpawnEnemyBullet(pos, dir.Rotate(t*spread).Mul(speed), damage, radius, BulletEnemy)
	}
}

func (w *World) updateBullets(dt float64) {
	bounds := w.Bounds.Inset(-80)
	for _, b := range w.Bullets.Live() {
		if !b.Active {
			continue
		}
		b.Pos = b.Pos.Add(b.Vel.Mul(dt))
		b.Life -= dt
		if b.Life <= 0 || !bounds.Contains(b.Pos) {
			b.Active = false
		}
	}
	w.Bullets.Compact(func(b *Bullet) bool { return b.Active })
}

// buildEnemyGrid inserts all live enemies into the spatial hash.
func (w *World) buildEnemyGrid() {
	w.EnemyGrid.Clear()
	for _, e := range w.Enemies.Live() {
		if !e.Active {
			continue
		}
		w.EnemyGrid.InsertCircle(e, e.Pos, e.Radius)
	}
}

func (w *World) resolveBulletHits() {
	w.buildEnemyGrid()
	for _, b := range w.Bullets.Live() {
		if !b.Active || b.Team != TeamPlayer {
			continue
		}
		w.EnemyGrid.Query(b.Pos, b.Radius+2, func(e *Enemy) {
			if !b.Active || !e.Active || e.LastHitID == b.ID {
				return
			}
			if !CircleHits(b.Pos, b.Radius, e.Pos, e.Radius) {
				return
			}
			e.LastHitID = b.ID
			w.Stats.Hits++
			w.Player.Energy = math.Min(w.Player.MaxEnergy, w.Player.Energy+0.55)
			w.DamageEnemy(e, b.Damage)
			w.SpawnHitSpark(b.Pos, e.Pos, b.Hue)
			if b.Pierce > 0 {
				b.Pierce--
			} else {
				b.Active = false
			}
		})
	}

	for _, b := range w.Bullets.Live() {
		if !b.Active || b.Team != TeamEnemy {
			continue
		}
		if CircleHits(b.Pos, b.Radius, w.Player.Pos, w.Player.Radius) {
			if w.Player.Damage(w, b.Damage) {
				b.Active = false
				w.SpawnHitSpark(b.Pos, w.Player.Pos, 4)
			}
		}
	}
	w.Bullets.Compact(func(b *Bullet) bool { return b.Active })
}

// ActivateNova consumes full energy to damage everything nearby and clear
// enemy projectiles in the blast radius.
func (w *World) ActivateNova() {
	if w.Player.Energy < w.Player.MaxEnergy || w.Over {
		return
	}
	w.Player.Energy = 0
	const radius = 330.0
	center := w.Player.Pos
	w.Emit(EventNova, center, 1)
	w.AddShake(18)
	w.SpawnNova(center, radius)
	w.SlowMo(0.45, 0.28)

	for _, e := range w.Enemies.Live() {
		if !e.Active {
			continue
		}
		if e.Pos.Dist(center) <= radius+e.Radius {
			w.DamageEnemy(e, 95)
		}
	}
	for _, b := range w.Bullets.Live() {
		if b.Active && b.Team == TeamEnemy && b.Pos.Dist(center) <= radius+40 {
			b.Active = false
		}
	}
}
