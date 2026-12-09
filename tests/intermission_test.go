package tests

import (
	"testing"

	"github.com/hesamkharazmi/voidstrike/internal/core"
)

func TestWaveIntermissionTimerCountsDown(t *testing.T) {
	w := core.NewWorld(73)
	w.Waves.StartNext(w)

	// Remove all queued spawns so the test can focus on wave-state timing.
	w.Waves.SpawnQueue = nil
	w.Waves.Phase = core.WaveIntermission
	w.Waves.Timer = 1

	w.Update(core.FixedStep, core.Input{})
	if w.Waves.Phase != core.WaveIntermission {
		t.Fatalf("phase after one fixed step = %v, want intermission", w.Waves.Phase)
	}
	if !(w.Waves.Timer < 1 && w.Waves.Timer >= 0) {
		t.Fatalf("timer after one fixed step = %v, want value in [0, 1)", w.Waves.Timer)
	}

	for i := 0; i < 120; i++ {
		w.Update(core.FixedStep, core.Input{})
	}
	if w.Waves.Phase == core.WaveIntermission {
		t.Fatalf("phase remained intermission after countdown; timer = %v", w.Waves.Timer)
	}
}
