// Package tests contains black-box integration tests that treat the game
// simulation as a library. They do not require a display or Ebitengine.
package tests

import (
	"math"
	"testing"

	"github.com/hesamkharazmi/voidstrike/internal/core"
)

// autopilot mimics an adequate player: aim at the closest threat, strafe
// around the middle of the screen and hold fire.
func autopilot(w *core.World) core.Input {
	in := core.Input{Fire: true}
	target := core.Vec2{}
	best := math.MaxFloat64
	for _, e := range w.Enemies.Live() {
		if !e.Active {
			continue
		}
		if d := e.Pos.Dist(w.Player.Pos); d < best {
			best = d
			target = e.Pos
		}
	}
	if best < math.MaxFloat64 {
		in.Aim = target
	} else {
		in.Aim = w.Player.Pos.Add(core.V(0, -100))
	}
	center := core.V(core.ScreenWidth/2, core.ScreenHeight-180)
	delta := center.Sub(w.Player.Pos)
	if delta.Len() > 40 {
		in.Move = delta.Norm()
	}
	return in
}

func TestLongRunStaysStable(t *testing.T) {
	w := core.NewWorld(2024)
	for i := 0; i < 60*40; i++ {
		w.Update(core.FixedStep, autopilot(w))
		if w.Over {
			w.Reset()
		}
		if w.Bullets.Len() > 4000 || w.Particles.Len() > 3000 {
			t.Fatalf("unbounded pools: bullets=%d particles=%d", w.Bullets.Len(), w.Particles.Len())
		}
	}
	if w.Score.Total <= 0 {
		t.Fatalf("autopilot scored nothing after 40s (waves=%d)", w.Waves.Wave)
	}
	if w.Waves.Wave < 2 {
		t.Fatalf("wave director stalled at wave %d", w.Waves.Wave)
	}
}

func TestFixedStepConsistency(t *testing.T) {
	// Two runs with identical seeds and identical input sequences must stay
	// bit-for-bit deterministic because the simulation consumes only dt.
	a := core.NewWorld(77)
	b := core.NewWorld(77)
	for i := 0; i < 600; i++ {
		in := core.Input{Move: core.V(0.3, 0), Aim: core.V(640, 100), Fire: true}
		a.Update(core.FixedStep, in)
		b.Update(core.FixedStep, in)
	}
	if a.Player.Pos.Dist(b.Player.Pos) > 1e-9 {
		t.Fatalf("player divergence: %v vs %v", a.Player.Pos, b.Player.Pos)
	}
	if a.Score.Total != b.Score.Total {
		t.Fatalf("score divergence: %d vs %d", a.Score.Total, b.Score.Total)
	}
}

func TestWaveProgressionReachesBoss(t *testing.T) {
	w := core.NewWorld(5)
	w.Waves.Wave = 4
	w.Waves.StartNext(w)
	for i := 0; i < 120; i++ {
		w.Update(core.FixedStep, core.Input{})
	}
	if !w.BossActive() {
		t.Fatal("boss should be present on wave 5")
	}
}
