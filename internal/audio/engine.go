// Package audio synthesises all music and sound effects at runtime. There are
// no external audio assets, which keeps the repository licence-clean and the
// WASM bundle self-contained.
package audio

import (
	"encoding/binary"
	"math"
	"math/rand"

	ebaudio "github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

// Kind identifies a sound effect.
type Kind int

const (
	Shoot Kind = iota
	EnemyShoot
	Explosion
	BigExplosion
	Hit
	Powerup
	Dash
	Nova
	Warning
	GameOver
	Combo
	kindCount
)

var cooldown = [kindCount]float64{
	Shoot: 0.03, EnemyShoot: 0.05, Explosion: 0.035, BigExplosion: 0.2,
	Hit: 0.04, Powerup: 0.08, Dash: 0.1, Nova: 0.3, Warning: 0.5,
	GameOver: 1, Combo: 0.1,
}

// Engine owns the audio context and generated players.
type Engine struct {
	ctx     *ebaudio.Context
	players [kindCount]*ebaudio.Player
	music   *ebaudio.Player

	musicVolume float64
	sfxVolume   float64
	muted       bool

	clock   float64
	last    [kindCount]float64
	musicOn bool
}

// New creates the audio context and generates all clips.
func New() *Engine {
	e := &Engine{
		ctx:         ebaudio.NewContext(sampleRate),
		musicVolume: 0.34,
		sfxVolume:   0.7,
	}
	clips := [kindCount][]byte{}
	clips[Shoot] = synth(0.09, shootWave)
	clips[EnemyShoot] = synth(0.11, enemyShootWave)
	clips[Explosion] = synth(0.42, explosionWave)
	clips[BigExplosion] = synth(1.1, bigExplosionWave)
	clips[Hit] = synth(0.13, hitWave)
	clips[Powerup] = synth(0.34, powerupWave)
	clips[Dash] = synth(0.22, dashWave)
	clips[Nova] = synth(1.0, novaWave)
	clips[Warning] = synth(0.9, warningWave)
	clips[GameOver] = synth(1.4, gameOverWave)
	clips[Combo] = synth(0.12, comboWave)

	for kind := Kind(0); kind < kindCount; kind++ {
		e.players[kind] = ebaudio.NewPlayerFromBytes(e.ctx, clips[kind])
		e.players[kind].SetVolume(0)
	}
	e.music = ebaudio.NewPlayerFromBytes(e.ctx, musicTrack())
	e.music.SetVolume(0)
	return e
}

// Update keeps the soundtrack looping and advances cooldowns.
func (e *Engine) Update(dt float64) {
	if dt <= 0 {
		return
	}
	e.clock += dt
	if e.musicOn && e.music != nil && !e.music.IsPlaying() {
		_ = e.music.Rewind()
		e.music.Play()
	}
}

// StartMusic begins the looping soundtrack.
func (e *Engine) StartMusic() {
	e.musicOn = true
	if e.music == nil || e.music.IsPlaying() {
		return
	}
	e.applyVolumes()
	_ = e.music.Rewind()
	e.music.Play()
}

// Play triggers a sound effect with an intensity multiplier.
func (e *Engine) Play(kind Kind, intensity float64) {
	if kind < 0 || kind >= kindCount || e.sfxVolume <= 0 || e.muted {
		return
	}
	if e.clock-e.last[kind] < cooldown[kind] {
		return
	}
	e.last[kind] = e.clock
	p := e.players[kind]
	if p == nil {
		return
	}
	vol := clamp01(e.sfxVolume * clamp01(intensity))
	p.SetVolume(vol)
	_ = p.Rewind()
	p.Play()
}

// SetVolumes updates mixer levels (0..1).
func (e *Engine) SetVolumes(music, sfx float64) {
	e.musicVolume = clamp01(music)
	e.sfxVolume = clamp01(sfx)
	e.applyVolumes()
}

// SetMuted silences or restores all output.
func (e *Engine) SetMuted(muted bool) {
	e.muted = muted
	e.applyVolumes()
}

// Muted reports the current mute state.
func (e *Engine) Muted() bool { return e.muted }

func (e *Engine) applyVolumes() {
	music := e.musicVolume
	if e.muted {
		music = 0
	}
	if e.music != nil {
		e.music.SetVolume(music)
	}
}

// Close stops playback and releases the context.
func (e *Engine) Close() {
	for _, p := range e.players {
		if p != nil {
			p.Pause()
		}
	}
	if e.music != nil {
		e.music.Pause()
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// synth renders a stereo 16-bit PCM clip.
func synth(duration float64, wave func(t float64) (float64, float64)) []byte {
	samples := int(sampleRate * duration)
	buf := make([]byte, samples*4)
	for i := 0; i < samples; i++ {
		t := float64(i) / sampleRate
		l, r := wave(t)
		// Soft clip via tanh keeps dense explosions from crackling.
		l = math.Tanh(l * 1.1)
		r = math.Tanh(r * 1.1)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(int16(l*32767)))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(int16(r*32767)))
	}
	return buf
}

func env(t, attack, decay float64) float64 {
	if t < 0 || t > attack+decay {
		return 0
	}
	if t < attack {
		return t / attack
	}
	return math.Exp(-(t - attack) / (decay * 0.35))
}

func sine(freq, t float64) float64 { return math.Sin(2 * math.Pi * freq * t) }

func tri(freq, t float64) float64 {
	p := math.Mod(freq*t, 1)
	if p < 0.5 {
		return p*4 - 1
	}
	return 3 - p*4
}

func square(freq, t float64) float64 {
	if math.Mod(freq*t, 1) < 0.5 {
		return 1
	}
	return -1
}

func note(freq, t, start, length float64) float64 {
	if t < start || t > start+length {
		return 0
	}
	x := t - start
	return math.Sin(2*math.Pi*freq*x) * math.Exp(-x/0.22) * 0.5
}

func shootWave(t float64) (float64, float64) {
	f := 760 + 900*math.Exp(-t*55)
	v := sine(f, t) * math.Exp(-t*28) * 0.55
	v += sine(f*2, t) * math.Exp(-t*50) * 0.12
	return v, v
}

func enemyShootWave(t float64) (float64, float64) {
	f := 260 - 90*math.Exp(-t*20)
	v := square(f, t) * math.Exp(-t*24) * 0.16
	v += sine(f*0.5, t) * math.Exp(-t*18) * 0.12
	return v, v
}

func explosionWave(t float64) (float64, float64) {
	rng := rand.New(rand.NewSource(17 + int64(t*10000)%7))
	_ = rng
	n := noiseAt(t, 3)
	e := math.Exp(-t * 9)
	v := n*e*0.5 + sine(90-40*t, t)*math.Exp(-t*7)*0.5
	return v, v * 0.94
}

func bigExplosionWave(t float64) (float64, float64) {
	firstL, _ := explosionWave(t)
	secondL, _ := explosionWave(math.Max(0, t-0.18))
	e := math.Exp(-t * 3.2)
	v := (firstL*0.8 + secondL*0.5) * e
	v += sine(52, t) * math.Exp(-t*2.4) * 0.45
	return v, v * 0.9
}

func hitWave(t float64) (float64, float64) {
	v := noiseAt(t, 11)*math.Exp(-t*30)*0.35 + sine(160, t)*math.Exp(-t*22)*0.3
	return v, v
}

func powerupWave(t float64) (float64, float64) {
	freqs := []float64{523.25, 659.25, 783.99, 1046.5}
	v := 0.0
	for i, f := range freqs {
		v += note(f, t, float64(i)*0.06, 0.14)
	}
	v += sine(1567, t) * math.Exp(-t*12) * 0.06
	return v, v
}

func dashWave(t float64) (float64, float64) {
	f := 220 + 1400*t*4
	v := noiseAt(t, 5)*math.Exp(-t*14)*0.22 + sine(f, t)*math.Exp(-t*10)*0.18
	return v, v * 1.1
}

func novaWave(t float64) (float64, float64) {
	f := 120 + 2400*t*t*1.4
	v := sine(f, t)*math.Exp(-t*2.6)*0.32 + noiseAt(t, 9)*math.Exp(-t*4)*0.25
	v += sine(48, t) * math.Exp(-t*2.2) * 0.4
	return v, v
}

func warningWave(t float64) (float64, float64) {
	gate := math.Mod(t, 0.6)
	vol := math.Exp(-gate * 5)
	f := 138.0
	if math.Mod(t, 1.2) > 0.6 {
		f = 104
	}
	v := square(f, t)*vol*0.18 + sine(f*2, t)*vol*0.08
	return v, v
}

func gameOverWave(t float64) (float64, float64) {
	notes := []float64{392, 311, 261.6, 196, 130.8}
	v := 0.0
	for i, f := range notes {
		start := float64(i) * 0.22
		if t >= start {
			x := t - start
			v += math.Sin(2*math.Pi*f*x) * math.Exp(-x*2.2) * 0.28
		}
	}
	return v, v
}

func comboWave(t float64) (float64, float64) {
	f := 1046 + 400*t*8
	v := sine(f, t) * math.Exp(-t*24) * 0.22
	return v, v
}

func noiseAt(t float64, seed int64) float64 {
	// Deterministic value noise avoids allocating an RNG per sample.
	x := t * sampleRate
	i := int64(x)
	frac := x - float64(i)
	a := hashNoise(i, seed)
	b := hashNoise(i+1, seed)
	return a + (b-a)*frac
}

func hashNoise(i, seed int64) float64 {
	x := uint64(i)*0x9E3779B97F4A7C15 + uint64(seed)*0xBF58476D1CE4E5B9
	x ^= x >> 30
	x *= 0xBF58476D1CE4E5B9
	x ^= x >> 27
	x *= 0x94D049BB133111EB
	x ^= x >> 31
	return float64(x%20001)/10000 - 1
}

// musicTrack builds a seamless 16-second synthwave loop.
func musicTrack() []byte {
	const duration = 16.0
	chords := [][3]float64{
		{220.00, 261.63, 329.63}, // A minor
		{174.61, 220.00, 261.63}, // F major
		{261.63, 329.63, 392.00}, // C major
		{196.00, 246.94, 293.66}, // G major
	}
	bassRoots := []float64{110, 87.31, 130.81, 98}

	return synth(duration, func(t float64) (float64, float64) {
		bar := int(t/4) % 4
		local := math.Mod(t, 4)
		chord := chords[bar]

		// Bass on every beat with a square/sine blend.
		beat := math.Mod(t, 0.5)
		bassEnv := math.Exp(-beat * 6)
		bass := sine(bassRoots[bar], t)*0.20 + tri(bassRoots[bar]*2, t)*0.05
		bass *= bassEnv

		// Arpeggio: two octaves of chord tones in sixteenth-ish pulses.
		step := int(math.Mod(t, 2) / 0.25)
		arpFreqs := []float64{chord[0], chord[1], chord[2], chord[0] * 2, chord[2], chord[1], chord[0] * 2, chord[2] * 2}
		arp := sine(arpFreqs[step%len(arpFreqs)], t) * 0.07 * math.Exp(-math.Mod(t, 0.25)*9)

		// Pad: slow swelling chord tones.
		padEnv := 0.5 - 0.5*math.Cos(math.Pi*math.Min(1, local/4))
		pad := (sine(chord[0], t) + sine(chord[1], t)*0.8 + sine(chord[2], t)*0.6) * 0.035 * padEnv

		// Kick on the beat, hat on the offbeat.
		kick := sine(48+90*math.Exp(-beat*22), t) * math.Exp(-beat*10) * 0.32
		off := math.Mod(t+0.25, 0.5)
		hat := noiseAt(t, 21) * math.Exp(-off*60) * 0.05

		// Gentle sidechain pump on pads/arp.
		pump := 0.6 + 0.4*(1-math.Exp(-beat*10))
		l := (bass + (arp+pad)*pump + kick + hat) * 0.9
		r := (bass*0.96 + (arp*1.08+pad)*pump + kick + hat*0.8) * 0.9
		return l, r
	})
}
