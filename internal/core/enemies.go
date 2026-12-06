package core

import "math"

func (e *Enemy) setState(s EnemyState) {
	e.State = s
	e.StateTime = 0
}

func moveToward(e *Enemy, target Vec2, speed, dt float64) {
	delta := target.Sub(e.Pos)
	dist := delta.Len()
	if dist < 0.5 {
		e.Vel = e.Vel.Mul(math.Exp(-8 * dt))
		return
	}
	desired := delta.Div(dist).Mul(speed)
	e.Vel = e.Vel.Lerp(desired, 1-math.Exp(-6*dt))
	e.Pos = e.Pos.Add(e.Vel.Mul(dt))
}

// updateEnemies advances every hostile entity, then resolves contact damage.
func (w *World) updateEnemies(dt float64) {
	for _, e := range w.Enemies.Live() {
		if !e.Active {
			continue
		}
		e.Age += dt
		e.StateTime += dt
		e.Flash = math.Max(0, e.Flash-dt*5)
		e.Invuln = math.Max(0, e.Invuln-dt)
		e.ContactCooldown = math.Max(0, e.ContactCooldown-dt)

		if e.IsBoss() {
			w.updateBoss(e, dt)
			continue
		}

		switch e.State {
		case EnemyEntering:
			w.updateEntering(e, dt)
		case EnemyCombat:
			w.updateCombat(e, dt)
		case EnemyWindup:
			w.updateWindup(e, dt)
		case EnemyDashing:
			w.updateDashing(e, dt)
		case EnemyRecovering:
			e.Vel = e.Vel.Mul(math.Exp(-5 * dt))
			e.Pos = e.Pos.Add(e.Vel.Mul(dt))
			if e.StateTime > 0.75 {
				e.setState(EnemyCombat)
			}
		}
	}

	if !w.Over {
		for _, e := range w.Enemies.Live() {
			if !e.Active || !CircleHits(e.Pos, e.Radius, w.Player.Pos, w.Player.Radius) {
				continue
			}
			if e.IsBoss() {
				if e.ContactCooldown <= 0 {
					w.Player.Damage(w, e.ContactDamage())
					e.ContactCooldown = 0.8
				}
				continue
			}
			w.Player.Damage(w, e.ContactDamage())
			w.DestroyEnemy(e)
		}
	}

	w.Enemies.Compact(func(e *Enemy) bool { return e.Active })
}

func (w *World) updateEntering(e *Enemy, dt float64) {
	speed := 320.0
	switch e.Type {
	case EnemySentinel:
		speed = 190
	case EnemyWeaver:
		speed = 300
	}
	moveToward(e, e.Target, speed, dt)
	e.Angle = e.Vel.Angle() + math.Pi/2
	if e.Pos.Dist(e.Target) < 12 || e.StateTime > 3.5 {
		e.Anchor = e.Pos
		e.setState(EnemyCombat)
	}
}

func (w *World) updateCombat(e *Enemy, dt float64) {
	difficulty := e.Scale
	switch e.Type {
	case EnemyDrone:
		bob := V(math.Sin(e.Age*e.Frequency+e.Phase)*e.Amplitude*0.7,
			math.Cos(e.Age*e.Frequency*1.7+e.Phase)*18)
		drift := V((w.Player.Pos.X-e.Anchor.X)*0.12, 0)
		moveToward(e, e.Anchor.Add(bob).Add(drift), 80+18*difficulty, dt)
		e.Angle = e.Vel.Angle() + math.Pi/2
		w.enemyCountdownFire(e, dt, 2.35/difficulty, func() {
			w.AimedShot(e.Pos, w.Player.Pos, 280+20*difficulty, 9*difficulty, 6)
			w.Emit(EventEnemyShoot, e.Pos, 0.5)
		})
	case EnemyWeaver:
		offset := V(math.Sin(e.Age*e.Frequency+e.Phase)*190,
			math.Sin(e.Age*e.Frequency*2.3+e.Phase)*34)
		e.Pos = e.Anchor.Add(offset)
		e.Angle = math.Cos(e.Age*e.Frequency+e.Phase) * 0.5
		w.enemyCountdownFire(e, dt, 2.5/difficulty, func() {
			dir := w.Player.Pos.Sub(e.Pos).Norm()
			w.Fan(e.Pos, dir, 3, 0.42, 300+18*difficulty, 8*difficulty, 5.5)
			w.Emit(EventEnemyShoot, e.Pos, 0.6)
		})
	case EnemyCharger:
		moveToward(e, w.Player.Pos, 160+20*difficulty, dt)
		e.Angle = e.Vel.Angle() + math.Pi/2
		if e.StateTime > 0.85 {
			e.setState(EnemyWindup)
		}
	case EnemySentinel:
		drift := V(math.Sin(e.Age*0.8+e.Phase)*30, math.Cos(e.Age*0.6+e.Phase)*18)
		moveToward(e, e.Anchor.Add(drift), 70, dt)
		e.Angle += dt * 0.9
		w.enemyCountdownFire(e, dt, 2.7/difficulty, func() {
			w.RadialBurst(e.Pos, 8, 210+14*difficulty, 10*difficulty, 6, e.Angle)
			w.Emit(EventEnemyShoot, e.Pos, 0.8)
		})
	}
}

func (w *World) updateWindup(e *Enemy, dt float64) {
	e.Pos = e.Pos.Add(e.Vel.Mul(dt))
	e.Vel = e.Vel.Mul(math.Exp(-4 * dt))
	e.Flash = math.Max(e.Flash, 0.35+0.65*Clamp01(e.StateTime/0.9))
	if e.StateTime > 0.9 {
		dir := w.Player.Pos.Sub(e.Pos).Norm()
		if dir.LenSq() == 0 {
			dir = V(0, 1)
		}
		e.Vel = dir.Mul(760 + 90*e.Scale)
		e.Angle = dir.Angle() + math.Pi/2
		e.setState(EnemyDashing)
		w.Emit(EventDash, e.Pos, 0.6)
	}
}

func (w *World) updateDashing(e *Enemy, dt float64) {
	e.Pos = e.Pos.Add(e.Vel.Mul(dt))
	bounds := w.Bounds.Inset(-10)
	if !bounds.Contains(e.Pos) || e.StateTime > 0.62 {
		e.Pos.X = Clamp(e.Pos.X, w.Bounds.X+e.Radius, w.Bounds.Right()-e.Radius)
		e.Pos.Y = Clamp(e.Pos.Y, w.Bounds.Y+e.Radius, w.Bounds.Bottom()-e.Radius)
		e.setState(EnemyRecovering)
	}
}

func (w *World) enemyCountdownFire(e *Enemy, dt, interval float64, fire func()) {
	e.FireTimer -= dt
	if e.FireTimer > 0 {
		return
	}
	e.FireTimer = interval * (0.85 + w.RNG.Float64()*0.3)
	fire()
}

// DamageEnemy applies damage from a bullet or area effect.
func (w *World) DamageEnemy(e *Enemy, damage float64) {
	if !e.Active || e.Invuln > 0 || damage <= 0 {
		return
	}
	e.Health -= damage
	e.Flash = 1
	if e.Health <= 0 {
		e.Health = 0
		w.KillEnemy(e)
	}
}

// KillEnemy destroys an enemy, awards score and rolls a drop.
func (w *World) KillEnemy(e *Enemy) {
	if !e.Active {
		return
	}
	e.Active = false
	w.Stats.Kills++
	w.Player.Energy = math.Min(w.Player.MaxEnergy, w.Player.Energy+3.5)

	if e.IsBoss() {
		w.Waves.BossActive = false
		w.SpawnBigExplosion(e.Pos, 3.2)
		w.AddShake(26)
		w.SlowMo(0.32, 0.9)
		w.Emit(EventBossDefeated, e.Pos, 1)
		w.Announce("SECTOR SECURED", "capital ship destroyed", 2.6)
		for i := 0; i < 5; i++ {
			angle := float64(i)/5*2*math.Pi + w.RNG.Float64()*0.4
			pos := e.Pos.Add(FromAngle(angle).Mul(50 + w.RNG.Float64()*40))
			w.DropPowerup(pos)
		}
	} else {
		scale := 1.0
		if e.Type == EnemySentinel {
			scale = 1.7
		}
		w.SpawnExplosion(e.Pos, scale, 4)
		w.AddShake(2.5 + scale*2)
		w.Emit(EventExplosion, e.Pos, scale)
		if w.RNG.Float64() < e.DropChance() {
			w.DropPowerup(e.Pos)
		}
	}

	gained := w.Score.AddKill(e.ScoreValue())
	w.SpawnFloatText(e.Pos, "+"+itoa64(gained), 2)
	if w.Score.Combo > 0 && w.Score.Combo%10 == 0 {
		w.Emit(EventComboMilestone, e.Pos, 1)
		w.SpawnFloatText(e.Pos.Add(V(0, -26)), "COMBO x"+itoa(w.Score.Combo), 5)
	}
}

// DestroyEnemy removes an enemy without score (collisions, despawns).
func (w *World) DestroyEnemy(e *Enemy) {
	if !e.Active {
		return
	}
	e.Active = false
	if e.IsBoss() {
		return
	}
	w.SpawnExplosion(e.Pos, 1, 4)
	w.Emit(EventExplosion, e.Pos, 0.8)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	var buf [20]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

func itoa64(v int64) string {
	if v == 0 {
		return "0"
	}
	negative := v < 0
	if negative {
		v = -v
	}
	var buf [24]byte
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	if negative {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
