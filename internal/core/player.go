package core

import "math"

// Player is the persistent ship state for a run.
type Player struct {
	Pos      Vec2
	Vel      Vec2
	Radius   float64
	AimAngle float64

	Health      float64
	MaxHealth   float64
	Shield      float64
	MaxShield   float64
	ShieldDelay float64

	Energy    float64
	MaxEnergy float64

	Weapon      int
	WeaponLevel [3]int
	Unlocked    [3]bool
	SwitchFlash float64

	FireTimer    float64
	RapidTimer   float64
	DashTimer    float64
	DashCooldown float64
	DashDir      Vec2
	Invuln       float64
	HitFlash     float64
	TimeSinceHit float64
	EnginePhase  float64
	Thruster     float64
}

// Weapon metadata shared by the simulation and the HUD.
type WeaponInfo struct {
	Name     string
	Short    string
	Interval float64
	Damage   float64
}

// Weapons describes the three unlockable weapons.
var Weapons = [3]WeaponInfo{
	{Name: "Pulse Cannon", Short: "PULSE", Interval: 0.16, Damage: 11},
	{Name: "Scatter Array", Short: "SCATTER", Interval: 0.34, Damage: 7},
	{Name: "Ion Lance", Short: "LANCE", Interval: 0.09, Damage: 6},
}

// NewPlayer returns a player at the centre-bottom of the screen.
func NewPlayer() *Player {
	p := &Player{
		Pos:       V(ScreenWidth/2, ScreenHeight-120),
		Radius:    16,
		MaxHealth: 100,
		Health:    100,
		MaxShield: 60,
		MaxEnergy: 100,
		Weapon:    0,
	}
	p.WeaponLevel[0] = 1
	p.Unlocked[0] = true
	return p
}

func (p *Player) reset() {
	*p = *NewPlayer()
}

// WeaponInterval returns the current delay between shots including buffs.
func (p *Player) WeaponInterval() float64 {
	base := Weapons[p.Weapon].Interval
	base *= 1 - 0.08*float64(p.WeaponLevel[p.Weapon]-1)
	if p.RapidTimer > 0 {
		base *= 0.55
	}
	return math.Max(base, 0.035)
}

// Update advances the player simulation by dt seconds.
func (p *Player) Update(w *World, in Input, dt float64) {
	p.TimeSinceHit += dt
	p.EnginePhase += dt * 14
	p.SwitchFlash = math.Max(0, p.SwitchFlash-dt*4)
	p.RapidTimer = math.Max(0, p.RapidTimer-dt)
	p.Invuln = math.Max(0, p.Invuln-dt)
	p.HitFlash = math.Max(0, p.HitFlash-dt*4)
	p.DashCooldown = math.Max(0, p.DashCooldown-dt)

	if p.Shield < p.MaxShield && p.TimeSinceHit > 3.2 {
		p.Shield = math.Min(p.MaxShield, p.Shield+14*dt)
	}
	p.Energy = math.Min(p.MaxEnergy, p.Energy+2.6*dt)

	p.handleSwitch(in)
	p.handleDash(w, in, dt)
	p.move(w, in, dt)
	p.aim(in)
	p.fire(w, in, dt)

	if in.Special && p.Energy >= p.MaxEnergy {
		w.ActivateNova()
	}
}

func (p *Player) handleSwitch(in Input) {
	if in.SwitchWeapon == 0 {
		return
	}
	for step := 1; step <= 3; step++ {
		next := (p.Weapon + in.SwitchWeapon*step + 30) % 3
		if p.Unlocked[next] {
			p.Weapon = next
			p.SwitchFlash = 1
			return
		}
	}
}

func (p *Player) handleDash(w *World, in Input, dt float64) {
	if p.DashTimer > 0 {
		p.DashTimer -= dt
		p.Pos = p.Pos.Add(p.DashDir.Mul(1250 * dt))
		p.Vel = p.DashDir.Mul(300)
		p.Invuln = math.Max(p.Invuln, 0.08)
		if w.Frame%2 == 0 {
			w.SpawnTrail(p.Pos, p.Vel, 7)
		}
		p.clampToBounds(w.Bounds)
		return
	}
	if !in.Dash || p.DashCooldown > 0 {
		return
	}
	dir := in.Move.Norm()
	if dir.LenSq() < 0.01 {
		dir = FromAngle(p.AimAngle)
	}
	p.DashDir = dir
	p.DashTimer = 0.16
	p.DashCooldown = 1.15
	p.Invuln = math.Max(p.Invuln, 0.26)
	w.AddShake(4)
	w.Emit(EventDash, p.Pos, 1)
	w.SpawnRing(p.Pos, 26, 90, 0.35, 0)
}

func (p *Player) move(w *World, in Input, dt float64) {
	if p.DashTimer > 0 {
		return
	}
	const maxSpeed = 425.0
	const accel = 3100.0
	desired := in.Move.Norm().Mul(maxSpeed)
	delta := desired.Sub(p.Vel)
	step := accel * dt
	if l := delta.Len(); l > step {
		delta = delta.Mul(step / l)
	}
	p.Vel = p.Vel.Add(delta)
	if in.Move.LenSq() < 0.01 {
		p.Vel = p.Vel.Mul(math.Exp(-6.5 * dt))
	}
	p.Vel = p.Vel.Limit(maxSpeed)
	p.Pos = p.Pos.Add(p.Vel.Mul(dt))
	p.clampToBounds(w.Bounds)
	p.Thruster = Clamp01(p.Vel.Len()/maxSpeed + 0.15)
}

func (p *Player) clampToBounds(bounds Rect) {
	m := p.Radius + 10
	p.Pos.X = Clamp(p.Pos.X, bounds.X+m, bounds.Right()-m)
	p.Pos.Y = Clamp(p.Pos.Y, bounds.Y+m, bounds.Bottom()-m)
}

func (p *Player) aim(in Input) {
	to := in.Aim.Sub(p.Pos)
	if to.LenSq() > 1 {
		p.AimAngle = to.Angle()
	}
}

func (p *Player) fire(w *World, in Input, dt float64) {
	p.FireTimer -= dt
	if !in.Fire || p.FireTimer > 0 || w.Over {
		return
	}
	p.FireTimer = p.WeaponInterval()
	dir := FromAngle(p.AimAngle)
	muzzle := p.Pos.Add(dir.Mul(p.Radius + 12))
	level := p.WeaponLevel[p.Weapon]

	switch p.Weapon {
	case 0:
		p.firePulse(w, muzzle, dir, level)
	case 1:
		p.fireScatter(w, muzzle, dir, level)
	case 2:
		p.fireLance(w, muzzle, dir, level)
	}
	w.Emit(EventShoot, muzzle, 1)
	w.SpawnMuzzle(muzzle, dir, p.Weapon)
}

func (p *Player) firePulse(w *World, muzzle, dir Vec2, level int) {
	dmgs := [3]float64{11, 10, 9}
	dmg := dmgs[ClampInt(level-1, 0, 2)]
	if level == 1 {
		w.SpawnPlayerBullet(muzzle, dir.Mul(940), dmg, BulletPulse, 1)
		return
	}
	offsets := []float64{-7, 7}
	if level >= 3 {
		offsets = []float64{-10, 0, 10}
	}
	for i, off := range offsets {
		side := dir.Rotate(math.Pi / 2).Mul(off)
		spread := 0.0
		if level >= 3 && i != 1 {
			spread = float64(i*2-1) * 0.055
		}
		w.SpawnPlayerBullet(muzzle.Add(side), dir.Rotate(spread).Mul(940), dmg, BulletPulse, 1)
	}
}

func (p *Player) fireScatter(w *World, muzzle, dir Vec2, level int) {
	count := 4 + level
	spread := 0.42
	for i := 0; i < count; i++ {
		t := float64(i)/float64(count-1) - 0.5
		angle := t * spread
		speed := 760 + w.RNG.Float64()*90
		w.SpawnPlayerBullet(muzzle, dir.Rotate(angle).Mul(speed), 6.5, BulletSpread, 1)
	}
}

func (p *Player) fireLance(w *World, muzzle, dir Vec2, level int) {
	pierce := 0
	if level >= 2 {
		pierce = 1
	}
	if level >= 3 {
		pierce = 3
	}
	w.SpawnPlayerBullet(muzzle, dir.Mul(1500), 5.5+float64(level), BulletLance, pierce)
	w.AddShake(0.6)
}

// Damage applies damage to shield first, then hull. It returns true if the
// player was actually hurt.
func (p *Player) Damage(w *World, amount float64) bool {
	if w.Over || p.Invuln > 0 || amount <= 0 {
		return false
	}
	p.TimeSinceHit = 0
	p.HitFlash = 1
	p.Invuln = 0.7
	w.AddShake(9)
	w.Stats.DamageTaken += amount

	if p.Shield > 0 {
		absorbed := math.Min(p.Shield, amount)
		p.Shield -= absorbed
		amount -= absorbed
		w.SpawnRing(p.Pos, p.Radius+9, 70, 0.3, 0)
		if p.Shield <= 0 {
			w.SpawnShieldBreak(p.Pos)
			w.AddShake(6)
		}
	}
	if amount <= 0 {
		w.Emit(EventPlayerHit, p.Pos, 0.6)
		return true
	}

	p.Health -= amount
	p.ScoreBreak(w)
	w.Emit(EventPlayerHit, p.Pos, 1)
	w.SpawnDamage(p.Pos, amount)
	if p.Health <= 0 {
		p.Health = 0
	}
	return true
}

func (p *Player) ScoreBreak(w *World) {
	if w.Score.Combo > 0 {
		w.Score.BreakCombo()
	}
}

// Heal restores hull health without exceeding the maximum.
func (p *Player) Heal(amount float64) {
	p.Health = math.Min(p.MaxHealth, p.Health+amount)
}

// AddShield restores shield points.
func (p *Player) AddShield(amount float64) {
	p.Shield = math.Min(p.MaxShield, p.Shield+amount)
	p.TimeSinceHit = math.Min(p.TimeSinceHit, 0.5)
}

// UnlockOrUpgradeWeapon unlocks the next weapon or raises the current level.
func (p *Player) UnlockOrUpgradeWeapon() bool {
	for i := 0; i < 3; i++ {
		if !p.Unlocked[i] {
			p.Unlocked[i] = true
			if p.WeaponLevel[i] == 0 {
				p.WeaponLevel[i] = 1
			}
			p.Weapon = i
			p.SwitchFlash = 1
			return true
		}
	}
	if p.WeaponLevel[p.Weapon] < 3 {
		p.WeaponLevel[p.Weapon]++
		return true
	}
	for i := 0; i < 3; i++ {
		if p.WeaponLevel[i] < 3 {
			p.WeaponLevel[i]++
			return true
		}
	}
	p.Energy = p.MaxEnergy
	return false
}

// ClampInt is a small helper used throughout the simulation.
func ClampInt(v, min, max int) int {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
