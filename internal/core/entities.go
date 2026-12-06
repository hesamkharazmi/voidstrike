package core

const (
	// ScreenWidth and ScreenHeight define the fixed logical resolution.
	ScreenWidth  = 1280
	ScreenHeight = 720

	// FixedStep is the simulation timestep. Rendering may run at any rate.
	FixedStep = 1.0 / 60.0
)

// Team determines who can damage whom.
type Team uint8

const (
	TeamPlayer Team = iota
	TeamEnemy
	TeamNeutral
)

// BulletKind selects projectile behaviour and visuals.
type BulletKind uint8

const (
	BulletPulse BulletKind = iota
	BulletSpread
	BulletLance
	BulletEnemy
	BulletBoss
)

// Bullet is a pooled projectile.
type Bullet struct {
	ID      int
	Pos     Vec2
	Vel     Vec2
	Radius  float64
	Damage  float64
	Life    float64
	MaxLife float64
	Team    Team
	Kind    BulletKind
	Pierce  int
	Active  bool
	Hue     int
}

// ParticleKind selects how a particle is rendered.
type ParticleKind uint8

const (
	ParticleSpark ParticleKind = iota
	ParticleSmoke
	ParticleRing
	ParticleText
	ParticleStreak
)

// Particle is a pooled visual effect particle.
type Particle struct {
	Pos     Vec2
	Vel     Vec2
	Life    float64
	MaxLife float64
	Size    float64
	Grow    float64
	Drag    float64
	Kind    ParticleKind
	Hue     int
	Text    string
	Active  bool
}

// PowerupType enumerates collectible upgrades.
type PowerupType uint8

const (
	PowerRepair PowerupType = iota
	PowerShield
	PowerWeapon
	PowerEnergy
	PowerOverdrive
	powerupCount
)

// Powerup is a pooled collectible.
type Powerup struct {
	Pos    Vec2
	Vel    Vec2
	Type   PowerupType
	Life   float64
	Spin   float64
	Radius float64
	Active bool
	Bob    float64
}

// EnemyType enumerates enemy archetypes.
type EnemyType uint8

const (
	EnemyDrone EnemyType = iota
	EnemyWeaver
	EnemyCharger
	EnemySentinel
	EnemyBoss
)

// EnemyState is the finite-state machine state for an enemy.
type EnemyState uint8

const (
	EnemyEntering EnemyState = iota
	EnemyCombat
	EnemyWindup
	EnemyDashing
	EnemyRecovering
	EnemyDying
)

// Enemy is a pooled hostile entity. Bosses reuse this struct with Type=Boss.
type Enemy struct {
	Pos             Vec2
	Vel             Vec2
	Radius          float64
	Angle           float64
	Spin            float64
	Scale           float64
	Type            EnemyType
	Health          float64
	MaxHealth       float64
	State           EnemyState
	StateTime       float64
	Age             float64
	FireTimer       float64
	Target          Vec2
	Anchor          Vec2
	Amplitude       float64
	Frequency       float64
	Phase           float64
	Flash           float64
	Invuln          float64
	LastHitID       int
	Active          bool
	Dropped         bool
	BossPhase       int
	PatternTimer    float64
	PatternAngle    float64
	SummonTimer     float64
	Seed            float64
	ContactCooldown float64
}

// SpawnEnemy creates an enemy of the given type at pos heading for target.
// scale is the wave difficulty multiplier (1.0 for wave one).
func SpawnEnemy(w *World, typ EnemyType, pos, target Vec2, scale float64) *Enemy {
	e := w.Enemies.Spawn()
	e.Pos = pos
	e.Target = target
	e.Anchor = target
	e.Type = typ
	e.State = EnemyEntering
	e.Active = true
	e.Scale = scale
	e.Seed = w.RNG.Float64() * 1000
	e.BossPhase = 1
	e.Health = enemyBaseHealth(typ) * scale
	e.MaxHealth = e.Health
	e.Radius = enemyBaseRadius(typ)
	e.FireTimer = 0.8 + w.RNG.Float64()*1.2
	e.Amplitude = 70 + w.RNG.Float64()*90
	e.Frequency = 0.7 + w.RNG.Float64()*0.7
	e.Phase = w.RNG.Float64() * 6.28
	e.Spin = w.RNG.Float64()*0.6 - 0.3
	if typ == EnemyBoss {
		e.Radius = 74
		e.Target = V(ScreenWidth/2, 170)
		e.Anchor = e.Target
		e.FireTimer = 1.6
	}
	return e
}

func enemyBaseHealth(typ EnemyType) float64 {
	switch typ {
	case EnemyDrone:
		return 26
	case EnemyWeaver:
		return 40
	case EnemyCharger:
		return 34
	case EnemySentinel:
		return 80
	case EnemyBoss:
		return 850
	default:
		return 30
	}
}

func enemyBaseRadius(typ EnemyType) float64 {
	switch typ {
	case EnemyDrone:
		return 17
	case EnemyWeaver:
		return 20
	case EnemyCharger:
		return 18
	case EnemySentinel:
		return 26
	case EnemyBoss:
		return 74
	default:
		return 18
	}
}

// ScoreValue returns the base score awarded for destroying the enemy.
func (e *Enemy) ScoreValue() int {
	switch e.Type {
	case EnemyDrone:
		return 100
	case EnemyWeaver:
		return 150
	case EnemyCharger:
		return 200
	case EnemySentinel:
		return 260
	case EnemyBoss:
		return 5000
	default:
		return 100
	}
}

// DropChance returns the probability of dropping a powerup on death.
func (e *Enemy) DropChance() float64 {
	switch e.Type {
	case EnemyDrone:
		return 0.09
	case EnemyWeaver:
		return 0.12
	case EnemyCharger:
		return 0.14
	case EnemySentinel:
		return 0.22
	case EnemyBoss:
		return 1
	default:
		return 0.1
	}
}

// ContactDamage returns damage dealt by touching the player.
func (e *Enemy) ContactDamage() float64 {
	switch e.Type {
	case EnemyCharger:
		return 26
	case EnemyBoss:
		return 34
	case EnemySentinel:
		return 22
	default:
		return 16
	}
}

// IsBoss reports whether the enemy is a boss.
func (e *Enemy) IsBoss() bool { return e.Type == EnemyBoss }
