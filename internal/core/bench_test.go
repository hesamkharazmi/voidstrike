package core

import (
	"math/rand"
	"testing"
)

func BenchmarkGridQuery(b *testing.B) {
	grid := NewGrid[int](64)
	rng := rand.New(rand.NewSource(7))
	for i := 0; i < 2000; i++ {
		grid.InsertCircle(i, V(rng.Float64()*ScreenWidth, rng.Float64()*ScreenHeight), 12)
	}
	b.ResetTimer()
	count := 0
	for i := 0; i < b.N; i++ {
		grid.Query(V(rng.Float64()*ScreenWidth, rng.Float64()*ScreenHeight), 40, func(int) {
			count++
		})
	}
	_ = count
}

func BenchmarkPoolChurn(b *testing.B) {
	pool := NewPool(func() *Particle { return &Particle{} })
	for i := 0; i < b.N; i++ {
		for j := 0; j < 64; j++ {
			p := pool.Spawn()
			p.Active = j%3 != 0
		}
		pool.Compact(func(p *Particle) bool { return p.Active })
	}
}

func BenchmarkWorldUpdate(b *testing.B) {
	w := NewWorld(42)
	w.Player.Energy = w.Player.MaxEnergy
	w.Waves.StartNext(w)
	in := Input{Move: V(0.4, -0.2), Aim: V(640, 200), Fire: true}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w.Update(FixedStep, in)
		if w.Over {
			w.Reset()
			w.Waves.StartNext(w)
		}
	}
}

func BenchmarkWaveGeneration(b *testing.B) {
	wm := NewWaveManager(1234)
	w := NewWorld(1234)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wm.Wave = i%20 + 1
		wm.SpawnQueue = wm.generate()
	}
	_ = w
}
