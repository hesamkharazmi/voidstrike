package core

// Input is the platform-independent snapshot of player intent for one update.
// The app package translates keyboard, mouse and gamepad state into this.
type Input struct {
	Move         Vec2
	Aim          Vec2
	Fire         bool
	Dash         bool
	Special      bool
	SwitchWeapon int // -1 for previous, +1 for next, 0 for no change
	Confirm      bool
	Pause        bool
}

// EventKind identifies a gameplay event that the presentation layer reacts to.
type EventKind int

const (
	EventShoot EventKind = iota
	EventEnemyShoot
	EventExplosion
	EventBigExplosion
	EventPlayerHit
	EventPowerup
	EventDash
	EventNova
	EventBossWarning
	EventBossDefeated
	EventComboMilestone
	EventGameOver
)

// Event is a fire-and-forget notification produced by the simulation.
// The simulation never depends on who consumes these events.
type Event struct {
	Kind      EventKind
	Pos       Vec2
	Intensity float64
	Value     int
}

// Emit appends an event to the queue for the current frame.
func (w *World) Emit(kind EventKind, pos Vec2, intensity float64) {
	w.Events = append(w.Events, Event{Kind: kind, Pos: pos, Intensity: intensity})
}
