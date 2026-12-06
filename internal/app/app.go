package app

import (
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hesamkharazmi/voidstrike/internal/audio"
	"github.com/hesamkharazmi/voidstrike/internal/core"
	"github.com/hesamkharazmi/voidstrike/internal/render"
	"github.com/hesamkharazmi/voidstrike/internal/storage"
)

// Version is shown in menus and can be overridden at build time with -ldflags.
var Version = "0.1.0"

type scene int

const (
	sceneMenu scene = iota
	scenePlaying
	scenePaused
	sceneGameOver
	sceneSettings
	sceneScores
	sceneHelp
)

// App implements ebiten.Game and owns the scene graph.
type App struct {
	renderer *render.Renderer
	audio    *audio.Engine
	store    *storage.Store
	world    *core.World

	scene       scene
	returnScene scene
	time        float64
	lock        float64

	menuIndex     int
	pauseIndex    int
	settingsIndex int

	reticle     core.Vec2
	lastMouse   core.Vec2
	cursorSeen  bool
	mouseMoved  bool
	musicPrimed bool

	best int64

	// Game-over / high-score entry state.
	qualified  bool
	saved      bool
	rank       int
	name       [3]byte
	nameIndex  int
	finalStats core.Stats
	finalScore int64
	finalWave  int

	toastMsg   string
	toastTimer float64
}

// New creates the application. Rendering resources are created lazily on the
// first Update, once Ebitengine's graphics context is ready.
func New() *App {
	store := storage.New()
	engine := audio.New()
	settings := store.Data().Settings
	engine.SetVolumes(settings.Music, settings.SFX)
	engine.StartMusic()

	a := &App{
		audio:       engine,
		store:       store,
		scene:       sceneMenu,
		reticle:     core.V(640, 300),
		lastMouse:   core.V(-1, -1),
		best:        store.Best(),
		name:        [3]byte{'A', 'C', 'E'},
		returnScene: sceneMenu,
	}
	return a
}

// Layout reports the fixed logical resolution. Ebitengine scales it to the
// window/canvas while the simulation stays resolution independent.
func (a *App) Layout(_, _ int) (int, int) {
	return core.ScreenWidth, core.ScreenHeight
}

func (a *App) ensureRenderer() error {
	if a.renderer != nil {
		return nil
	}
	r, err := render.New()
	if err != nil {
		return err
	}
	a.renderer = r
	return nil
}

// Update advances the active scene.
func (a *App) Update() error {
	if err := a.ensureRenderer(); err != nil {
		return err
	}
	dt := core.FixedStep
	a.time += dt
	if a.lock > 0 {
		a.lock -= dt
	}
	if a.toastTimer > 0 {
		a.toastTimer -= dt
	}
	a.audio.Update(dt)
	speed := 22.0
	if a.scene == scenePlaying {
		speed = 46
	}
	a.renderer.Advance(dt, speed)
	a.updatePointer()

	just := inpututil.AppendJustPressedKeys(nil)
	if len(just) > 0 && !a.musicPrimed {
		a.musicPrimed = true
		a.audio.StartMusic()
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		muted := !a.audio.Muted()
		a.audio.SetMuted(muted)
		if muted {
			a.showToast("AUDIO MUTED")
		} else {
			a.showToast("AUDIO ON")
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF) || inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
		if ebiten.IsFullscreen() {
			a.showToast("FULLSCREEN")
		} else {
			a.showToast("WINDOWED")
		}
	}

	switch a.scene {
	case sceneMenu:
		a.updateMenu()
	case scenePlaying:
		a.updatePlaying()
	case scenePaused:
		a.updatePaused()
	case sceneGameOver:
		a.updateGameOver()
	case sceneSettings:
		a.updateSettings()
	case sceneScores:
		a.updateScores()
	case sceneHelp:
		a.updateHelp()
	}
	return nil
}

func (a *App) updatePointer() {
	x, y := ebiten.CursorPositionF()
	pos := core.V(core.Clamp(x, 0, core.ScreenWidth), core.Clamp(y, 0, core.ScreenHeight))
	a.mouseMoved = pos.Dist(a.lastMouse) > 0.5
	if a.mouseMoved {
		a.cursorSeen = true
	}
	a.lastMouse = pos
	a.reticle = pos
}

func (a *App) showToast(message string) {
	a.toastMsg = message
	a.toastTimer = 1.6
}

func (a *App) updatePlaying() {
	if a.world == nil {
		a.startRun()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyP) {
		a.scene = scenePaused
		a.pauseIndex = 0
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		return
	}

	weaponKeys := [3]ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3}
	for i, key := range weaponKeys {
		if inpututil.IsKeyJustPressed(key) && a.world.Player.Unlocked[i] {
			a.world.Player.Weapon = i
			a.world.Player.SwitchFlash = 1
		}
	}

	in := core.Input{Aim: a.reticle}
	if a.lock <= 0 {
		in.Move = a.moveVector()
		in.Fire = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) ||
			ebiten.IsKeyPressed(ebiten.KeySpace) ||
			a.store.Data().Settings.AutoFire
		in.Dash = inpututil.IsKeyJustPressed(ebiten.KeyShift) ||
			inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
		in.Special = inpututil.IsKeyJustPressed(ebiten.KeyE)
		switch {
		case inpututil.IsKeyJustPressed(ebiten.KeyQ):
			in.SwitchWeapon = -1
		case inpututil.IsKeyJustPressed(ebiten.KeyTab):
			in.SwitchWeapon = 1
		}
		if _, wy := ebiten.Wheel(); wy != 0 {
			if wy > 0 {
				in.SwitchWeapon = -1
			} else {
				in.SwitchWeapon = 1
			}
		}
	}

	a.world.Update(core.FixedStep, in)
	a.handleEvents(a.world)

	if a.world.Over && a.world.OverTimer > 1.35 {
		a.finishRun()
	}
}

func (a *App) moveVector() core.Vec2 {
	v := core.Vec2{}
	if ebiten.IsKeyPressed(ebiten.KeyA) || ebiten.IsKeyPressed(ebiten.KeyLeft) {
		v.X -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) || ebiten.IsKeyPressed(ebiten.KeyRight) {
		v.X += 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) || ebiten.IsKeyPressed(ebiten.KeyUp) {
		v.Y -= 1
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) || ebiten.IsKeyPressed(ebiten.KeyDown) {
		v.Y += 1
	}
	return v.Norm()
}

func (a *App) handleEvents(w *core.World) {
	for _, ev := range w.Events {
		switch ev.Kind {
		case core.EventShoot:
			a.audio.Play(audio.Shoot, 0.65)
		case core.EventEnemyShoot:
			a.audio.Play(audio.EnemyShoot, 0.35+0.25*ev.Intensity)
		case core.EventExplosion:
			a.audio.Play(audio.Explosion, 0.55+0.3*ev.Intensity)
		case core.EventBigExplosion:
			a.audio.Play(audio.BigExplosion, 1)
		case core.EventPlayerHit:
			a.audio.Play(audio.Hit, 0.9)
		case core.EventPowerup:
			a.audio.Play(audio.Powerup, 0.9)
		case core.EventDash:
			a.audio.Play(audio.Dash, 0.65)
		case core.EventNova:
			a.audio.Play(audio.Nova, 1)
		case core.EventBossWarning:
			a.audio.Play(audio.Warning, 1)
		case core.EventBossDefeated:
			a.audio.Play(audio.BigExplosion, 1)
		case core.EventComboMilestone:
			a.audio.Play(audio.Combo, 0.8)
		case core.EventGameOver:
			a.audio.Play(audio.GameOver, 1)
		}
	}
}

func (a *App) startRun() {
	a.best = a.store.Best()
	seed := time.Now().UnixNano()
	a.world = core.NewWorld(seed)
	a.store.RecordRun(seed)
	a.scene = scenePlaying
	a.lock = 0.2
	a.qualified = false
	a.saved = false
	a.rank = 0
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
}

func (a *App) finishRun() {
	w := a.world
	a.finalStats = w.Stats
	a.finalScore = w.Score.Total
	a.finalWave = w.Waves.Wave
	if a.finalScore > a.best {
		a.best = a.finalScore
	}
	a.qualified = a.store.Qualifies(a.finalScore)
	a.saved = !a.qualified
	a.rank = 0
	a.name = [3]byte{'A', 'C', 'E'}
	a.nameIndex = 0
	a.scene = sceneGameOver
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

func (a *App) goMenu() {
	a.scene = sceneMenu
	a.menuIndex = 0
	a.world = nil
	a.lock = 0.1
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

func (a *App) mouseClickedIn(x, y, w, h float64) bool {
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return false
	}
	return a.reticle.X >= x && a.reticle.X <= x+w && a.reticle.Y >= y && a.reticle.Y <= y+h
}

// Draw renders the active scene.
func (a *App) Draw(screen *ebiten.Image) {
	if a.renderer == nil {
		screen.Fill(render.Ink)
		return
	}
	switch a.scene {
	case scenePlaying:
		a.renderer.DrawWorld(a.world)
		a.renderer.PresentBlit(screen, a.world)
		a.renderer.DrawHUD(screen, a.world, a.best)
		if a.cursorSeen && a.lock <= 0 {
			a.renderer.DrawCrosshair(screen, a.reticle, a.time)
		}
	case scenePaused:
		a.renderer.DrawWorld(a.world)
		a.renderer.PresentBlit(screen, a.world)
		a.renderer.DrawHUD(screen, a.world, a.best)
		a.drawPause(screen)
	case sceneGameOver:
		if a.world != nil {
			a.renderer.DrawWorld(a.world)
			a.renderer.PresentBlit(screen, a.world)
		}
		a.drawGameOver(screen)
	case sceneMenu:
		a.drawMenu(screen)
	case sceneSettings:
		a.drawSettings(screen)
	case sceneScores:
		a.drawScores(screen)
	case sceneHelp:
		a.drawHelp(screen)
	}
	if a.toastTimer > 0 {
		a.drawToast(screen)
	}
}

// Close flushes settings and stops audio.
func (a *App) Close() error {
	_ = a.store.Save()
	a.audio.Close()
	return nil
}

func clampIndex(v, n int) int {
	if n <= 0 {
		return 0
	}
	v %= n
	if v < 0 {
		v += n
	}
	return v
}
