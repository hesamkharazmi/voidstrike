package core

import (
	"math"
	"testing"
)

func emptyInput() Input { return Input{} }

func step(w *World, seconds float64, in Input) {
	steps := int(math.Round(seconds / FixedStep))
	for i := 0; i < steps; i++ {
		w.Update(FixedStep, in)
	}
}

func TestPlayerMovesWithDeltaTime(t *testing.T) {
	w := NewWorld(1)
	in := Input{Move: V(1, 0)}
	start := w.Player.Pos.X
	step(w, 0.5, in)
	if w.Player.Pos.X <= start {
		t.Fatalf("player did not move right: %v -> %v", start, w.Player.Pos.X)
	}
	if w.Player.Pos.X > ScreenWidth-w.Player.Radius {
		t.Fatal("player left the play area")
	}
}

func TestDashGrantsInvulnerability(t *testing.T) {
	w := NewWorld(2)
	w.Update(FixedStep, Input{Dash: true})
	if w.Player.Invuln <= 0 {
		t.Fatal("dash should grant invulnerability")
	}
	health := w.Player.Health
	shield := w.Player.Shield
	w.Player.Damage(w, 50)
	if w.Player.Health != health || w.Player.Shield != shield {
		t.Fatal("damage should be ignored while invulnerable")
	}
}

func TestShieldAbsorbsBeforeHull(t *testing.T) {
	w := NewWorld(3)
	w.Player.Invuln = 0
	w.Player.Shield = 40
	if !w.Player.Damage(w, 30) {
		t.Fatal("expected damage to register")
	}
	if w.Player.Health != 100 {
		t.Fatalf("health = %v, want 100", w.Player.Health)
	}
	if w.Player.Shield != 10 {
		t.Fatalf("shield = %v, want 10", w.Player.Shield)
	}

	w.Player.Invuln = 0
	w.Player.Damage(w, 30)
	if w.Player.Shield != 0 {
		t.Fatalf("shield = %v, want 0", w.Player.Shield)
	}
	if w.Player.Health != 80 {
		t.Fatalf("health = %v, want 80 after overflow", w.Player.Health)
	}
}

func TestBulletTravelIsDeltaTimeIndependent(t *testing.T) {
	shot := func(steps int) Vec2 {
		w := NewWorld(4)
		b := w.SpawnPlayerBullet(V(640, 400), V(0, -600), 10, BulletLance, 0)
		for i := 0; i < steps; i++ {
			w.Update(0.5/float64(steps), emptyInput())
		}
		return b.Pos
	}
	a := shot(30)
	b := shot(240)
	if a.Dist(b) > 0.5 {
		t.Fatalf("positions drifted by %v: %v vs %v", a.Dist(b), a, b)
	}
}

func TestEnemyDeathScoresAndDrops(t *testing.T) {
	w := NewWorld(5)
	e := SpawnEnemy(w, EnemyDrone, V(400, 200), V(400, 200), 1)
	before := w.Score.Total
	w.DamageEnemy(e, 9999)
	if e.Active {
		t.Fatal("enemy should be dead")
	}
	if w.Score.Total <= before {
		t.Fatalf("score did not increase: %d -> %d", before, w.Score.Total)
	}
	if w.Score.Combo != 1 {
		t.Fatalf("combo = %d, want 1", w.Score.Combo)
	}
	if w.Stats.Kills != 1 {
		t.Fatalf("kills = %d, want 1", w.Stats.Kills)
	}
}

func TestEnemyContactHurtsPlayer(t *testing.T) {
	w := NewWorld(6)
	w.Player.Shield = 0
	w.Player.Invuln = 0
	SpawnEnemy(w, EnemyDrone, w.Player.Pos, w.Player.Pos, 1)
	w.Update(FixedStep, emptyInput())
	if w.Player.Health >= 100 {
		t.Fatalf("health = %v, contact should hurt", w.Player.Health)
	}
}

func TestPowerupCollectsOnContact(t *testing.T) {
	w := NewWorld(7)
	w.Player.Health = 50
	p := w.SpawnPowerup(w.Player.Pos, PowerRepair)
	w.Update(FixedStep, emptyInput())
	if p.Active {
		t.Fatal("powerup should be collected")
	}
	if w.Player.Health <= 50 {
		t.Fatalf("health = %v, want healing", w.Player.Health)
	}
}

func TestNovaConsumesEnergyAndDamages(t *testing.T) {
	w := NewWorld(8)
	w.Player.Energy = w.Player.MaxEnergy
	e := SpawnEnemy(w, EnemySentinel, w.Player.Pos.Add(V(80, 0)), V(0, 0), 1)
	health := e.Health
	w.Update(FixedStep, Input{Special: true})
	if w.Player.Energy >= w.Player.MaxEnergy/2 {
		t.Fatalf("energy = %v, nova should consume the meter", w.Player.Energy)
	}
	if e.Health >= health {
		t.Fatalf("enemy health = %v, want less than %v", e.Health, health)
	}
}

func TestWaveManagerDeterministic(t *testing.T) {
	a := NewWorld(99)
	b := NewWorld(99)
	a.Waves.StartNext(a)
	b.Waves.StartNext(b)
	if len(a.Waves.SpawnQueue) != len(b.Waves.SpawnQueue) {
		t.Fatalf("queue lengths differ: %d vs %d", len(a.Waves.SpawnQueue), len(b.Waves.SpawnQueue))
	}
	for i := range a.Waves.SpawnQueue {
		if a.Waves.SpawnQueue[i].Type != b.Waves.SpawnQueue[i].Type {
			t.Fatalf("order %d differs: %v vs %v", i, a.Waves.SpawnQueue[i].Type, b.Waves.SpawnQueue[i].Type)
		}
	}
	if a.Waves.Wave != 1 {
		t.Fatalf("wave = %d, want 1", a.Waves.Wave)
	}
}

func TestBossWaveSpawnsBoss(t *testing.T) {
	w := NewWorld(11)
	w.Waves.Wave = 4
	w.Waves.StartNext(w)
	step(w, 1.0, emptyInput())
	if !w.BossActive() {
		t.Fatal("wave 5 should spawn a boss")
	}
	if frac := w.BossHealthFraction(); frac <= 0 || frac > 1 {
		t.Fatalf("boss fraction = %v", frac)
	}
}

func TestGameOverAfterHullDepleted(t *testing.T) {
	w := NewWorld(12)
	w.Player.Shield = 0
	w.Player.Invuln = 0
	w.Player.Health = 1
	w.Player.Damage(w, 5)
	w.Update(FixedStep, emptyInput())
	if !w.Over {
		t.Fatal("world should be over")
	}
	if w.Score.Best != w.Score.Total {
		t.Fatal("best score should be recorded")
	}
}

func TestResetKeepsBestScore(t *testing.T) {
	w := NewWorld(13)
	w.Score.Total = 1234
	w.Score.Best = 1234
	w.Reset()
	if w.Score.Total != 0 {
		t.Fatalf("total = %d, want 0", w.Score.Total)
	}
	if w.Score.Best != 1234 {
		t.Fatalf("best = %d, want 1234", w.Score.Best)
	}
	if w.Over {
		t.Fatal("reset world must not be over")
	}
}
