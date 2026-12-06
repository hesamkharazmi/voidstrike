package core

import (
	"math"
	"math/rand"
)

// Stats captures per-run metrics shown on the game over screen.
type Stats struct {
	Shots       int
	Hits        int
	Kills       int
	DamageTaken float64
	Time        float64
}

// Accuracy returns hit ratio in [0,1].
func (s Stats) Accuracy() float64 {
	if s.Shots == 0 {
		return 0
	}
	return math.Min(1, float64(s.Hits)/float64(s.Shots))
}

// Announcement is a timed banner rendered by the HUD.
type Announcement struct {
	Text     string
	Sub      string
	Timer    float64
	Duration float64
}

// World owns the complete simulation state for one run. It has no dependency
// on Ebitengine, which keeps it deterministic and unit-testable.
type World struct {
	Bounds Rect
	Player *Player
	Score  *Score
	Waves  *WaveManager
	RNG    *rand.Rand
	Seed   int64

	Enemies   *Pool[Enemy]
	Bullets   *Pool[Bullet]
	Particles *Pool[Particle]
	Powerups  *Pool[Powerup]

	EnemyGrid *Grid[*Enemy]
	BulletSeq int

	Time      float64
	Frame     int
	Over      bool
	OverTimer float64

	TimeScale       float64
	TimeScaleTarget float64
	slowTimer       float64

	Shake        float64
	Flash        float64
	BossFlash    float64
	Announcement Announcement

	Events []Event
	Stats  Stats

	lastMilestone int
}

// NewWorld creates a fresh run. The same seed always produces the same waves.
func NewWorld(seed int64) *World {
	w := &World{
		Bounds:          Rect{0, 0, ScreenWidth, ScreenHeight},
		Player:          NewPlayer(),
		Score:           &Score{},
		RNG:             rand.New(rand.NewSource(seed)),
		Seed:            seed,
		Enemies:         NewPool(func() *Enemy { return &Enemy{} }),
		Bullets:         NewPool(func() *Bullet { return &Bullet{} }),
		Particles:       NewPool(func() *Particle { return &Particle{} }),
		Powerups:        NewPool(func() *Powerup { return &Powerup{} }),
		EnemyGrid:       NewGrid[*Enemy](72),
		TimeScale:       1,
		TimeScaleTarget: 1,
	}
	w.Waves = NewWaveManager(seed)
	w.Announce("GET READY", "wave one inbound", 2)
	return w
}

// Reset starts another run while keeping the session high score.
func (w *World) Reset() {
	best := w.Score.Best
	seed := w.Seed + 1
	*w = *NewWorld(seed)
	w.Score.Best = best
}

// Announce displays a timed banner.
func (w *World) Announce(text, sub string, duration float64) {
	w.Announcement = Announcement{Text: text, Sub: sub, Timer: duration, Duration: duration}
}

// AddShake increases screen shake trauma.
func (w *World) AddShake(amount float64) {
	w.Shake = math.Min(32, w.Shake+amount)
}

// SlowMo requests a temporary time-scale change for dramatic beats.
func (w *World) SlowMo(scale, duration float64) {
	if scale <= 0 {
		return
	}
	w.TimeScaleTarget = scale
	w.slowTimer = duration
}

// Update advances the simulation. dt is in seconds and may be sub-divided by
// the caller for a fixed-timestep loop.
func (w *World) Update(dt float64, in Input) {
	if dt <= 0 {
		return
	}
	if dt > 0.05 {
		dt = 0.05
	}
	w.Events = w.Events[:0]
	w.Frame++
	w.Time += dt

	if w.slowTimer > 0 {
		w.slowTimer -= dt
		if w.slowTimer <= 0 {
			w.TimeScaleTarget = 1
		}
	}
	w.TimeScale = Damp(w.TimeScale, w.TimeScaleTarget, 4.5, dt)
	w.decayEffects(dt)

	if w.Over {
		w.OverTimer += dt
		w.updateBullets(dt * w.TimeScale)
		w.updateParticles(dt * w.TimeScale)
		return
	}

	sdt := dt * w.TimeScale
	w.Player.Update(w, in, sdt)
	if w.Player.Health <= 0 {
		w.triggerGameOver()
		return
	}

	w.Stats.Time += sdt
	w.updateEnemies(sdt)
	w.updateBullets(sdt)
	w.resolveBulletHits()
	w.updatePowerups(sdt)
	w.updateParticles(sdt)
	w.Waves.Update(w, sdt)
	w.Score.Update(sdt)

	w.Enemies.Compact(func(e *Enemy) bool { return e.Active })
	w.Bullets.Compact(func(b *Bullet) bool { return b.Active })
	w.Powerups.Compact(func(p *Powerup) bool { return p.Active })
	w.Particles.Compact(func(p *Particle) bool { return p.Active })

	if w.Announcement.Timer > 0 {
		w.Announcement.Timer = math.Max(0, w.Announcement.Timer-dt)
	}
	if w.Score.Combo > 0 && w.Score.Combo%10 == 0 && w.Score.Combo != w.lastMilestone {
		w.lastMilestone = w.Score.Combo
		w.Emit(EventComboMilestone, w.Player.Pos, 1)
	}
}

func (w *World) decayEffects(dt float64) {
	w.Shake *= math.Exp(-5.5 * dt)
	if w.Shake < 0.05 {
		w.Shake = 0
	}
	w.Flash = math.Max(0, w.Flash-dt*2.4)
	w.BossFlash = math.Max(0, w.BossFlash-dt*3)
}

func (w *World) triggerGameOver() {
	w.Over = true
	w.OverTimer = 0
	w.Player.Health = 0
	w.SpawnBigExplosion(w.Player.Pos, 2.2)
	w.AddShake(22)
	w.Emit(EventGameOver, w.Player.Pos, 1)
	w.SlowMo(0.3, 1.6)
	w.Score.Best = w.Score.Total
	w.Announce("SHIP DESTROYED", "", 2)
}

// CheckComboMilestone is retained for callers that want to force a milestone
// check after external score mutations.
func (w *World) CheckComboMilestone() {
	if w.Score.Combo > 0 && w.Score.Combo%10 == 0 && w.Score.Combo != w.lastMilestone {
		w.lastMilestone = w.Score.Combo
		w.Emit(EventComboMilestone, w.Player.Pos, 1)
	}
}
