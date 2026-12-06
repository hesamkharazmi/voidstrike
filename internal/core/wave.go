package core

import (
	"math"
	"math/rand"
)

// WavePhase is the high-level state of the wave director.
type WavePhase uint8

const (
	WaveIntermission WavePhase = iota
	WaveSpawning
	WaveFighting
)

// SpawnOrder describes one queued enemy arrival.
type SpawnOrder struct {
	Type   EnemyType
	Pos    Vec2
	Target Vec2
	At     float64
}

// WaveManager procedurally composes waves from a deterministic seed.
type WaveManager struct {
	Wave       int
	Phase      WavePhase
	Timer      float64
	Scale      float64
	Seed       int64
	SpawnQueue []SpawnOrder
	cursor     int
	BossActive bool
}

// NewWaveManager returns a director ready for wave one.
func NewWaveManager(seed int64) *WaveManager {
	return &WaveManager{
		Phase: WaveIntermission,
		Timer: 1.4,
		Scale: 1,
		Seed:  seed,
	}
}

// Update advances wave timing and spawns queued enemies.
func (wm *WaveManager) Update(w *World, dt float64) {
	switch wm.Phase {
	case WaveIntermission:
		wm.Timer -= dt
		if wm.Timer <= 0 {
			wm.StartNext(w)
		}
	case WaveSpawning:
		wm.Timer += dt
		for wm.cursor < len(wm.SpawnQueue) {
			order := wm.SpawnQueue[wm.cursor]
			if order.At > wm.Timer {
				break
			}
			e := SpawnEnemy(w, order.Type, order.Pos, order.Target, wm.Scale)
			wm.cursor++
			if order.Type == EnemyBoss {
				e.Invuln = 0.6
				wm.BossActive = true
			}
		}
		if wm.cursor >= len(wm.SpawnQueue) {
			wm.Phase = WaveFighting
		}
	case WaveFighting:
		if wm.BossActive && !w.BossActive() {
			wm.BossActive = false
		}
		if w.Enemies.Len() == 0 {
			wm.Phase = WaveIntermission
			wm.Timer = 2.8
			if wm.Wave > 0 {
				w.Announce("WAVE CLEAR", "regroup and rearm", 1.8)
				w.Score.Total += int64(wm.Wave * 50)
				w.Player.Energy = math.Min(w.Player.MaxEnergy, w.Player.Energy+12)
			}
		}
	}
}

// StartNext begins the next wave immediately.
func (wm *WaveManager) StartNext(w *World) {
	wm.Wave++
	wm.Scale = math.Min(2.3, 1+0.075*float64(wm.Wave-1))
	wm.Timer = 0
	wm.cursor = 0
	wm.SpawnQueue = wm.generate()
	wm.Phase = WaveSpawning

	if wm.Wave%5 == 0 {
		w.Announce("WARNING", "capital ship signature detected", 2.4)
		w.Emit(EventBossWarning, V(ScreenWidth/2, 120), 1)
		w.AddShake(6)
	} else {
		w.Announce("WAVE "+itoa(wm.Wave), waveSubtitle(wm.Wave), 1.6)
	}
}

func waveSubtitle(wave int) string {
	switch {
	case wave == 1:
		return "hostiles inbound"
	case wave < 5:
		return "the swarm thickens"
	case wave < 10:
		return "stay mobile, pilot"
	default:
		return "deep space engagement"
	}
}

func (wm *WaveManager) generate() []SpawnOrder {
	rng := rand.New(rand.NewSource(wm.Seed + int64(wm.Wave)*7919))
	if wm.Wave%5 == 0 {
		orders := []SpawnOrder{{
			Type:   EnemyBoss,
			Pos:    V(ScreenWidth/2, -130),
			Target: V(ScreenWidth/2, 170),
			At:     0.2,
		}}
		for i := 0; i < 2; i++ {
			side := -1.0
			if i == 1 {
				side = 1
			}
			orders = append(orders, SpawnOrder{
				Type:   EnemyDrone,
				Pos:    V(ScreenWidth/2+side*380, -30),
				Target: V(ScreenWidth/2+side*320, 330),
				At:     2.5 + float64(i)*0.4,
			})
		}
		return orders
	}

	budget := 4 + wm.Wave*2
	type costed struct {
		typ  EnemyType
		cost int
	}
	pool := []costed{{EnemyDrone, 1}}
	if wm.Wave >= 2 {
		pool = append(pool, costed{EnemyWeaver, 2})
	}
	if wm.Wave >= 3 {
		pool = append(pool, costed{EnemyCharger, 2})
	}
	if wm.Wave >= 4 {
		pool = append(pool, costed{EnemySentinel, 3})
	}

	targets := formation(rng, budget)
	orders := make([]SpawnOrder, 0, len(targets))
	at := 0.15
	for _, target := range targets {
		affordable := pool[:0]
		for _, c := range pool {
			if c.cost <= budget {
				affordable = append(affordable, c)
			}
		}
		if len(affordable) == 0 {
			break
		}
		pick := affordable[rng.Intn(len(affordable))]
		budget -= pick.cost

		pos := V(target.X+rng.Float64()*80-40, -40)
		if rng.Float64() < 0.22 {
			if rng.Intn(2) == 0 {
				pos = V(-40, target.Y+rng.Float64()*60-30)
			} else {
				pos = V(ScreenWidth+40, target.Y+rng.Float64()*60-30)
			}
		}
		orders = append(orders, SpawnOrder{
			Type:   pick.typ,
			Pos:    pos,
			Target: target,
			At:     at,
		})
		at += 0.16 + rng.Float64()*0.12
	}
	return orders
}

func formation(rng *rand.Rand, budget int) []Vec2 {
	count := ClampInt(budget/2+3, 4, 14)
	kind := rng.Intn(4)
	out := make([]Vec2, 0, count)
	centerX := float64(ScreenWidth) / 2
	spacing := math.Min(170, 900/float64(count+1))

	for i := 0; i < count; i++ {
		t := float64(i) - float64(count-1)/2
		switch kind {
		case 0: // arc
			x := centerX + t*spacing
			y := 170 + math.Abs(t)*26
			out = append(out, V(x, y))
		case 1: // line
			out = append(out, V(centerX+t*spacing, 150+float64(i%2)*40))
		case 2: // vee
			x := centerX + t*spacing*0.8
			y := 150 + math.Abs(t)*34
			out = append(out, V(x, y))
		default: // two clusters
			side := -1.0
			if i%2 == 0 {
				side = 1
			}
			out = append(out, V(centerX+side*(180+float64(i/2)*46), 150+float64(i/2%3)*54))
		}
	}
	return out
}
