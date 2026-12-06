package core

import "math"

const (
	comboWindow   = 4.0
	maxMultiplier = 8.0
	comboPerKill  = 0.25
)

// Score tracks points, the kill combo and the resulting multiplier.
type Score struct {
	Total      int64
	Combo      int
	ComboTimer float64
	Best       int64
	Kills      int
}

// Multiplier returns the current score multiplier.
func (s *Score) Multiplier() float64 {
	m := 1 + float64(s.Combo)*comboPerKill
	return math.Min(m, maxMultiplier)
}

// AddKill awards base points scaled by the current multiplier and extends the
// combo window. It returns the points actually awarded.
func (s *Score) AddKill(base int) int64 {
	s.Combo++
	s.ComboTimer = comboWindow
	s.Kills++
	gained := int64(float64(base) * s.Multiplier())
	s.Total += gained
	if s.Total > s.Best {
		s.Best = s.Total
	}
	return gained
}

// Update decays the combo when the window elapses.
func (s *Score) Update(dt float64) {
	if s.Combo == 0 {
		return
	}
	s.ComboTimer -= dt
	if s.ComboTimer <= 0 {
		s.Combo = 0
		s.ComboTimer = 0
	}
}

// BreakCombo resets the combo immediately (used when the player is hit).
func (s *Score) BreakCombo() {
	s.Combo = 0
	s.ComboTimer = 0
}

// Reset starts a new run while retaining the session best.
func (s *Score) Reset() {
	best := s.Best
	*s = Score{Best: best}
}
