package core

import "math"

type cellKey struct {
	x, y int
}

// Grid is a uniform spatial hash. Only cell centres are kept, so callers that
// need large objects covered must insert them into every overlapped cell.
type Grid[T comparable] struct {
	cellSize float64
	cells    map[cellKey][]T
}

// NewGrid returns a grid with the given cell size in world units.
func NewGrid[T comparable](cellSize float64) *Grid[T] {
	if cellSize <= 0 {
		cellSize = 64
	}
	return &Grid[T]{cellSize: cellSize, cells: make(map[cellKey][]T)}
}

func (g *Grid[T]) key(pos Vec2) cellKey {
	return cellKey{
		x: int(math.Floor(pos.X / g.cellSize)),
		y: int(math.Floor(pos.Y / g.cellSize)),
	}
}

// Clear removes all entries while keeping the allocated map buckets.
func (g *Grid[T]) Clear() {
	for k := range g.cells {
		delete(g.cells, k)
	}
}

// Insert adds v at pos.
func (g *Grid[T]) Insert(v T, pos Vec2) {
	k := g.key(pos)
	g.cells[k] = append(g.cells[k], v)
}

// InsertCircle adds v to every cell its bounding box overlaps.
func (g *Grid[T]) InsertCircle(v T, pos Vec2, radius float64) {
	if radius <= 0 {
		g.Insert(v, pos)
		return
	}
	min := g.key(Vec2{pos.X - radius, pos.Y - radius})
	max := g.key(Vec2{pos.X + radius, pos.Y + radius})
	for y := min.y; y <= max.y; y++ {
		for x := min.x; x <= max.x; x++ {
			k := cellKey{x, y}
			g.cells[k] = append(g.cells[k], v)
		}
	}
}

// Query calls fn for every value in cells overlapping the circle's bounds.
// A value inserted into several cells may be reported more than once, so
// callers should guard against duplicate hits.
func (g *Grid[T]) Query(center Vec2, radius float64, fn func(T)) {
	min := g.key(Vec2{center.X - radius, center.Y - radius})
	max := g.key(Vec2{center.X + radius, center.Y + radius})
	for y := min.y; y <= max.y; y++ {
		for x := min.x; x <= max.x; x++ {
			for _, v := range g.cells[cellKey{x, y}] {
				fn(v)
			}
		}
	}
}

// CellCount exposes the number of occupied cells (useful for tests/metrics).
func (g *Grid[T]) CellCount() int { return len(g.cells) }

// CellSize returns the configured cell size.
func (g *Grid[T]) CellSize() float64 { return g.cellSize }
