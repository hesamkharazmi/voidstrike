package core

import "math"

// DropPowerup spawns a weighted random powerup at pos, favouring repairs when
// the player is in danger.
func (w *World) DropPowerup(pos Vec2) *Powerup {
	weights := [powerupCount]float64{26, 22, 26, 14, 12}
	if w.Player.Health/w.Player.MaxHealth < 0.4 {
		weights[PowerRepair] += 22
	}
	total := 0.0
	for _, v := range weights {
		total += v
	}
	roll := w.RNG.Float64() * total
	typ := PowerRepair
	for i, v := range weights {
		roll -= v
		if roll <= 0 {
			typ = PowerupType(i)
			break
		}
	}
	return w.SpawnPowerup(pos, typ)
}

// SpawnPowerup adds a collectible at pos.
func (w *World) SpawnPowerup(pos Vec2, typ PowerupType) *Powerup {
	p := w.Powerups.Spawn()
	p.Pos = pos
	p.Vel = V(w.RNG.Float64()*36-18, 34+w.RNG.Float64()*22)
	p.Type = typ
	p.Life = 14
	p.Radius = 15
	p.Spin = w.RNG.Float64() * 6.28
	p.Bob = w.RNG.Float64() * 6.28
	p.Active = true
	return p
}

// PowerupLabel returns the HUD name of a powerup.
func PowerupLabel(t PowerupType) string {
	switch t {
	case PowerRepair:
		return "HULL"
	case PowerShield:
		return "SHIELD"
	case PowerWeapon:
		return "WEAPON"
	case PowerEnergy:
		return "ENERGY"
	case PowerOverdrive:
		return "OVERDRIVE"
	default:
		return "?"
	}
}

func (w *World) updatePowerups(dt float64) {
	for _, p := range w.Powerups.Live() {
		if !p.Active {
			continue
		}
		p.Life -= dt
		p.Spin += dt * 1.8
		p.Bob += dt * 3.2
		p.Pos = p.Pos.Add(p.Vel.Mul(dt))
		p.Vel.X = Damp(p.Vel.X, 0, 1.2, dt)
		p.Vel.Y = Damp(p.Vel.Y, 20, 1.2, dt)
		if p.Pos.Y > w.Bounds.Bottom()+40 || p.Life <= 0 {
			p.Active = false
			continue
		}
		if CircleHits(p.Pos, p.Radius+6, w.Player.Pos, w.Player.Radius) {
			w.collectPowerup(p)
			p.Active = false
		}
	}
	w.Powerups.Compact(func(p *Powerup) bool { return p.Active })
}

func (w *World) collectPowerup(p *Powerup) {
	hue := 0
	switch p.Type {
	case PowerRepair:
		w.Player.Heal(30)
		w.SpawnFloatText(p.Pos, "+30 HULL", 2)
	case PowerShield:
		w.Player.AddShield(35)
		w.SpawnFloatText(p.Pos, "SHIELD +35", 0)
		hue = 0
	case PowerWeapon:
		w.Player.UnlockOrUpgradeWeapon()
		w.SpawnFloatText(p.Pos, w.Player.WeaponStatus(), 1)
		hue = 1
	case PowerEnergy:
		w.Player.Energy = math.Min(w.Player.MaxEnergy, w.Player.Energy+50)
		w.SpawnFloatText(p.Pos, "+50 ENERGY", 3)
		hue = 3
	case PowerOverdrive:
		w.Player.Energy = w.Player.MaxEnergy
		w.SpawnFloatText(p.Pos, "NOVA READY", 5)
		hue = 5
	}
	w.SpawnPickup(p.Pos, hue)
	w.Emit(EventPowerup, p.Pos, 1)
}

// WeaponStatus returns a short human readable label for the current weapon.
func (p *Player) WeaponStatus() string {
	level := p.WeaponLevel[p.Weapon]
	suffix := ""
	switch level {
	case 2:
		suffix = " II"
	case 3:
		suffix = " III"
	}
	if level <= 1 {
		suffix = ""
	}
	return Weapons[p.Weapon].Short + suffix
}
