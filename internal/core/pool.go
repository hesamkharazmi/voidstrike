package core

// Pool is a small object pool used for projectiles, particles and enemies.
// Live objects are stored contiguously so the hot update loop stays cache
// friendly; reclaimed objects are reused before allocating new ones.
type Pool[T any] struct {
	live  []*T
	free  []*T
	alloc func() *T
}

// NewPool creates a pool that allocates objects with alloc.
func NewPool[T any](alloc func() *T) *Pool[T] {
	if alloc == nil {
		alloc = func() *T { return new(T) }
	}
	return &Pool[T]{alloc: alloc}
}

// Spawn returns a zeroed (or recycled) object and appends it to the live set.
func (p *Pool[T]) Spawn() *T {
	var item *T
	if n := len(p.free); n > 0 {
		item = p.free[n-1]
		p.free = p.free[:n-1]
		*item = *new(T)
	} else {
		item = p.alloc()
	}
	p.live = append(p.live, item)
	return item
}

// Live returns the live objects. The slice is owned by the pool and must not
// be retained across frames.
func (p *Pool[T]) Live() []*T { return p.live }

// Len returns the number of live objects.
func (p *Pool[T]) Len() int { return len(p.live) }

// Compact removes every object for which keep returns false and recycles it.
// The order of the remaining objects is not preserved.
func (p *Pool[T]) Compact(keep func(*T) bool) {
	n := 0
	for _, item := range p.live {
		if keep(item) {
			p.live[n] = item
			n++
			continue
		}
		p.free = append(p.free, item)
	}
	for i := n; i < len(p.live); i++ {
		p.live[i] = nil
	}
	p.live = p.live[:n]
}

// Reset recycles every live object.
func (p *Pool[T]) Reset() {
	p.free = append(p.free, p.live...)
	for i := range p.live {
		p.live[i] = nil
	}
	p.live = p.live[:0]
}

// PoolStats reports allocation reuse for tests and benchmarks.
func (p *Pool[T]) PoolStats() (live, free int) { return len(p.live), len(p.free) }
