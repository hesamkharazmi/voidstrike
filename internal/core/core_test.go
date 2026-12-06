package core

import (
	"math"
	"testing"
)

func TestVecBasics(t *testing.T) {
	a := V(3, 4)
	if math.Abs(a.Len()-5) > 1e-9 {
		t.Fatalf("length = %v, want 5", a.Len())
	}
	if got := a.Norm().Len(); math.Abs(got-1) > 1e-9 {
		t.Fatalf("normal length = %v, want 1", got)
	}
	if got := V(0, 0).Norm(); got != (Vec2{}) {
		t.Fatalf("zero normal = %v, want zero", got)
	}
	if got := a.Limit(2).Len(); math.Abs(got-2) > 1e-9 {
		t.Fatalf("limited length = %v, want 2", got)
	}
	if got := V(1, 0).Rotate(math.Pi / 2); math.Abs(got.X) > 1e-9 || math.Abs(got.Y-1) > 1e-9 {
		t.Fatalf("rotate = %v, want (0,1)", got)
	}
	if !CircleHits(V(0, 0), 5, V(9, 0), 5) {
		t.Fatal("expected circles to touch")
	}
	if CircleHits(V(0, 0), 1, V(5, 0), 1) {
		t.Fatal("expected circles to miss")
	}
}

func TestPoolReusesObjects(t *testing.T) {
	p := NewPool(func() *Bullet { return &Bullet{} })
	a := p.Spawn()
	b := p.Spawn()
	a.Active = true
	b.Active = true
	if live, free := p.PoolStats(); live != 2 || free != 0 {
		t.Fatalf("stats = %d/%d, want 2/0", live, free)
	}
	a.Active = false
	p.Compact(func(item *Bullet) bool { return item.Active })
	if live, free := p.PoolStats(); live != 1 || free != 1 {
		t.Fatalf("stats = %d/%d, want 1/1", live, free)
	}
	reused := p.Spawn()
	if reused != a {
		t.Fatal("expected the reclaimed bullet to be reused")
	}
	if reused.Active {
		t.Fatal("recycled objects must be zeroed")
	}
}

func TestGridQuery(t *testing.T) {
	grid := NewGrid[string](64)
	grid.InsertCircle("near", V(100, 100), 30)
	grid.Insert("far", V(900, 600))
	grid.InsertCircle("large", V(110, 105), 90)

	found := map[string]int{}
	grid.Query(V(105, 100), 10, func(v string) { found[v]++ })
	if found["near"] == 0 || found["large"] == 0 {
		t.Fatalf("expected near objects, got %v", found)
	}
	if found["far"] != 0 {
		t.Fatalf("far object should not be reported: %v", found)
	}
	grid.Clear()
	if grid.CellCount() != 0 {
		t.Fatalf("cell count after clear = %d", grid.CellCount())
	}
}

func TestScoreComboAndDecay(t *testing.T) {
	s := &Score{}
	first := s.AddKill(100)
	if first != 125 { // 100 * 1.25 after the first kill
		t.Fatalf("first kill = %d, want 125", first)
	}
	if s.Combo != 1 {
		t.Fatalf("combo = %d, want 1", s.Combo)
	}
	s.AddKill(100)
	if s.Multiplier() != 1.5 {
		t.Fatalf("multiplier = %v, want 1.5", s.Multiplier())
	}
	s.Update(comboWindow + 0.1)
	if s.Combo != 0 || s.Multiplier() != 1 {
		t.Fatal("combo should expire")
	}
	if s.Best != s.Total {
		t.Fatalf("best = %d, total = %d", s.Best, s.Total)
	}
}

func TestGlobLikeBounds(t *testing.T) {
	r := Rect{0, 0, 100, 50}
	if !r.Contains(V(0, 0)) || !r.Contains(V(100, 50)) {
		t.Fatal("corners should be inside")
	}
	if r.Contains(V(101, 10)) {
		t.Fatal("outside point reported inside")
	}
	if got := r.Inset(10); got.W != 80 || got.H != 30 {
		t.Fatalf("inset = %+v", got)
	}
}
