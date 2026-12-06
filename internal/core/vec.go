package core

import "math"

// Vec2 is a two-dimensional vector used for positions, velocities and sizes.
type Vec2 struct {
	X, Y float64
}

// V builds a Vec2.
func V(x, y float64) Vec2 { return Vec2{X: x, Y: y} }

func (a Vec2) Add(b Vec2) Vec2    { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2    { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Mul(s float64) Vec2 { return Vec2{a.X * s, a.Y * s} }
func (a Vec2) Div(s float64) Vec2 {
	if s == 0 {
		return Vec2{}
	}
	return Vec2{a.X / s, a.Y / s}
}

func (a Vec2) LenSq() float64 { return a.X*a.X + a.Y*a.Y }
func (a Vec2) Len() float64   { return math.Sqrt(a.LenSq()) }

// Norm returns a unit vector; the zero vector stays zero.
func (a Vec2) Norm() Vec2 {
	l := a.Len()
	if l < 1e-9 {
		return Vec2{}
	}
	return a.Div(l)
}

// Limit caps the vector length at max.
func (a Vec2) Limit(max float64) Vec2 {
	if l := a.Len(); l > max && l > 0 {
		return a.Mul(max / l)
	}
	return a
}

func (a Vec2) Dot(b Vec2) float64 { return a.X*b.X + a.Y*b.Y }

func (a Vec2) Dist(b Vec2) float64   { return a.Sub(b).Len() }
func (a Vec2) DistSq(b Vec2) float64 { return a.Sub(b).LenSq() }

// Angle returns the heading in radians, with +Y pointing down as in screen space.
func (a Vec2) Angle() float64 { return math.Atan2(a.Y, a.X) }

func (a Vec2) Rotate(radians float64) Vec2 {
	c, s := math.Cos(radians), math.Sin(radians)
	return Vec2{a.X*c - a.Y*s, a.X*s + a.Y*c}
}

func (a Vec2) Lerp(b Vec2, t float64) Vec2 {
	return Vec2{a.X + (b.X-a.X)*t, a.Y + (b.Y-a.Y)*t}
}

// FromAngle returns a unit vector pointing at the given angle.
func FromAngle(radians float64) Vec2 {
	return Vec2{math.Cos(radians), math.Sin(radians)}
}

// Clamp restricts v to [min, max].
func Clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// Clamp01 restricts v to [0, 1].
func Clamp01(v float64) float64 { return Clamp(v, 0, 1) }

// Approach moves current toward target by at most delta.
func Approach(current, target, delta float64) float64 {
	if current < target {
		return math.Min(current+delta, target)
	}
	return math.Max(current-delta, target)
}

// Damp applies exponential smoothing that is stable for any delta time.
func Damp(current, target, rate, dt float64) float64 {
	return target + (current-target)*math.Exp(-rate*dt)
}

// Rect is an axis-aligned rectangle. X and Y are the top-left corner.
type Rect struct {
	X, Y, W, H float64
}

func (r Rect) Center() Vec2    { return Vec2{r.X + r.W/2, r.Y + r.H/2} }
func (r Rect) Right() float64  { return r.X + r.W }
func (r Rect) Bottom() float64 { return r.Y + r.H }

func (r Rect) Contains(p Vec2) bool {
	return p.X >= r.X && p.X <= r.Right() && p.Y >= r.Y && p.Y <= r.Bottom()
}

func (r Rect) Inset(margin float64) Rect {
	return Rect{r.X + margin, r.Y + margin, r.W - 2*margin, r.H - 2*margin}
}

// CircleHits reports whether two circles overlap.
func CircleHits(a Vec2, ar float64, b Vec2, br float64) bool {
	rr := ar + br
	return a.DistSq(b) <= rr*rr
}

// SegmentCircleHits reports whether segment a->b intersects a circle.
func SegmentCircleHits(a, b Vec2, center Vec2, radius float64) bool {
	ab := b.Sub(a)
	t := Clamp(center.Sub(a).Dot(ab)/math.Max(ab.LenSq(), 1e-9), 0, 1)
	return a.Add(ab.Mul(t)).DistSq(center) <= radius*radius
}
