package app

import (
	"fmt"
	"math"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/hesamkharazmi/voidstrike/internal/audio"
	"github.com/hesamkharazmi/voidstrike/internal/core"
	"github.com/hesamkharazmi/voidstrike/internal/render"
	"github.com/hesamkharazmi/voidstrike/internal/storage"
)

var (
	menuLabels = []string{"START RUN", "HIGH SCORES", "SETTINGS", "HOW TO PLAY"}
	menuHints  = []string{
		"deploy into the sector",
		"local leaderboard",
		"audio, shake and control options",
		"controls and combat tips",
	}
	menuRects = []core.Rect{
		{X: 520, Y: 402, W: 240, H: 42},
		{X: 520, Y: 456, W: 240, H: 42},
		{X: 520, Y: 510, W: 240, H: 42},
		{X: 520, Y: 564, W: 240, H: 42},
	}
	pauseLabels = []string{"RESUME", "RESTART", "SETTINGS", "ABORT RUN"}
	pauseRects  = []core.Rect{
		{X: 480, Y: 278, W: 320, H: 42},
		{X: 480, Y: 320, W: 320, H: 42},
		{X: 480, Y: 362, W: 320, H: 42},
		{X: 480, Y: 404, W: 320, H: 42},
	}
	settingsLabels = []string{
		"MUSIC VOLUME", "SFX VOLUME", "SCREEN SHAKE", "AUTO-FIRE", "FULLSCREEN",
	}
)

func (a *App) updateMenu() {
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		a.menuIndex = clampIndex(a.menuIndex-1, len(menuLabels))
		a.audio.Play(audio.Combo, 0.35)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		a.menuIndex = clampIndex(a.menuIndex+1, len(menuLabels))
		a.audio.Play(audio.Combo, 0.35)
	}
	if a.mouseMoved {
		for i, r := range menuRects {
			if r.Contains(a.reticle) {
				a.menuIndex = i
			}
		}
	}
	for i, r := range menuRects {
		if a.mouseClickedIn(r.X, r.Y, r.W, r.H) {
			a.menuIndex = i
			a.activateMenu()
			return
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.activateMenu()
	}
}

func (a *App) activateMenu() {
	a.audio.Play(audio.Powerup, 0.55)
	switch a.menuIndex {
	case 0:
		a.startRun()
	case 1:
		a.scene = sceneScores
	case 2:
		a.returnScene = sceneMenu
		a.settingsIndex = 0
		a.scene = sceneSettings
	case 3:
		a.scene = sceneHelp
	}
}

func (a *App) drawMenu(screen *ebiten.Image) {
	r := a.renderer
	r.DrawBackground(screen)
	r.DrawVignette(screen)

	if a.best > 0 {
		r.Text(screen, fmt.Sprintf("BEST  %07d", a.best), 24, 24, 14, render.Fade(render.Amber, 0.8), true)
	}
	r.TextRight(screen, "v"+Version, 1256, 24, 13, render.Fade(render.Dim, 0.7), false)

	r.DrawLogo(screen, 640, 236, a.time)

	for i, label := range menuLabels {
		rect := menuRects[i]
		r.MenuItem(screen, rect.X, rect.Y, rect.W, rect.H, label, i == a.menuIndex, a.time)
	}
	hint := menuHints[a.menuIndex]
	r.TextCenter(screen, hint, 640, 628, 14, render.Fade(render.Dim, 0.85), false)
	r.DrawFooter(screen, "W/S · MOUSE TO SELECT      ENTER TO CONFIRM      M MUTE      F FULLSCREEN")
}

func (a *App) updatePaused() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyP) {
		a.resume()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		a.pauseIndex = clampIndex(a.pauseIndex-1, len(pauseLabels))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		a.pauseIndex = clampIndex(a.pauseIndex+1, len(pauseLabels))
	}
	if a.mouseMoved {
		for i, rect := range pauseRects {
			if rect.Contains(a.reticle) {
				a.pauseIndex = i
			}
		}
	}
	for i, rect := range pauseRects {
		if a.mouseClickedIn(rect.X, rect.Y, rect.W, rect.H) {
			a.pauseIndex = i
			a.activatePause()
			return
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.activatePause()
	}
}

func (a *App) activatePause() {
	a.audio.Play(audio.Combo, 0.5)
	switch a.pauseIndex {
	case 0:
		a.resume()
	case 1:
		a.startRun()
	case 2:
		a.returnScene = scenePaused
		a.settingsIndex = 0
		a.scene = sceneSettings
	case 3:
		a.goMenu()
	}
}

func (a *App) resume() {
	a.scene = scenePlaying
	a.lock = 0.1
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
}

func (a *App) drawPause(screen *ebiten.Image) {
	a.renderer.OverlayDark(screen, 0.66)
	a.renderer.Panel(screen, 440, 190, 400, 330, render.Fade(render.Cyan, 0.5))
	a.renderer.GlowTextCenter(screen, "PAUSED", 640, 216, 36, render.White, render.Cyan, true)
	a.renderer.TextCenter(screen, fmt.Sprintf("WAVE %02d  ·  SCORE %07d", a.world.Waves.Wave, a.world.Score.Total),
		640, 260, 13, render.Fade(render.Dim, 0.9), false)
	for i, label := range pauseLabels {
		rect := pauseRects[i]
		a.renderer.MenuItem(screen, rect.X+50, rect.Y, rect.W-100, rect.H, label, i == a.pauseIndex, a.time)
	}
	a.renderer.DrawFooter(screen, "ESC TO RESUME")
}

func (a *App) updateSettings() {
	n := len(settingsLabels)
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeyW) {
		a.settingsIndex = clampIndex(a.settingsIndex-1, n)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		a.settingsIndex = clampIndex(a.settingsIndex+1, n)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) || inpututil.IsKeyJustPressed(ebiten.KeyA) {
		a.adjustSetting(a.settingsIndex, -1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) || inpututil.IsKeyJustPressed(ebiten.KeyD) {
		a.adjustSetting(a.settingsIndex, 1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if a.settingsIndex >= 2 {
			a.adjustSetting(a.settingsIndex, 1)
		}
	}
	for i := 0; i < n; i++ {
		y := 210.0 + float64(i)*62
		if a.mouseClickedIn(400, y-8, 480, 44) {
			a.settingsIndex = i
			if i >= 2 {
				a.adjustSetting(i, 1)
			}
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		a.closeSettings()
	}
}

func (a *App) adjustSetting(index, dir int) {
	settings := &a.store.Data().Settings
	switch index {
	case 0:
		settings.Music = snapVolume(settings.Music + float64(dir)*0.1)
		a.audio.SetVolumes(settings.Music, settings.SFX)
	case 1:
		settings.SFX = snapVolume(settings.SFX + float64(dir)*0.1)
		a.audio.SetVolumes(settings.Music, settings.SFX)
		a.audio.Play(audio.Shoot, 0.6)
	case 2:
		settings.Shake = !settings.Shake
	case 3:
		settings.AutoFire = !settings.AutoFire
	case 4:
		ebiten.SetFullscreen(!ebiten.IsFullscreen())
	}
}

func (a *App) closeSettings() {
	_ = a.store.Save()
	a.scene = a.returnScene
	if a.scene == scenePaused {
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
	}
	a.showToast("SETTINGS SAVED")
}

func snapVolume(v float64) float64 {
	v = math.Round(v*10) / 10
	return core.Clamp(v, 0, 1)
}

func (a *App) drawSettings(screen *ebiten.Image) {
	r := a.renderer
	r.DrawBackground(screen)
	r.DrawVignette(screen)
	r.OverlayDark(screen, 0.35)
	r.Panel(screen, 350, 100, 580, 520, render.Fade(render.Purple, 0.55))
	r.GlowTextCenter(screen, "SETTINGS", 640, 126, 34, render.White, render.Purple, true)

	settings := a.store.Data().Settings
	for i, label := range settingsLabels {
		y := 202.0 + float64(i)*62
		selected := i == a.settingsIndex
		if selected {
			vector.DrawFilledRect(screen, 380, float32(y-8), 520, 46, render.Fade(render.Cyan, 0.07), false)
			vector.StrokeLine(screen, 380, float32(y-8), 380, float32(y+38), 2.4, render.Fade(render.Cyan, 0.9), true)
		}
		clr := render.Fade(render.Dim, 0.9)
		if selected {
			clr = render.White
		}
		r.Text(screen, label, 404, y, 20, clr, true)

		value := ""
		switch i {
		case 0:
			value = fmt.Sprintf("%d%%", int(settings.Music*100))
		case 1:
			value = fmt.Sprintf("%d%%", int(settings.SFX*100))
		case 2:
			value = onOff(settings.Shake)
		case 3:
			value = onOff(settings.AutoFire)
		case 4:
			value = onOff(ebiten.IsFullscreen())
		}
		r.TextRight(screen, value, 884, y, 20, render.Fade(render.Cyan, 0.95), true)

		if i < 2 {
			frac := settings.Music
			if i == 1 {
				frac = settings.SFX
			}
			vector.DrawFilledRect(screen, 640, float32(y+6), 240, 6, render.Fade(render.Ink, 0.8), false)
			vector.DrawFilledRect(screen, 640, float32(y+6), float32(240*frac), 6, render.Fade(render.Cyan, 0.65), false)
		}
	}
	r.TextCenter(screen, "←/→ ADJUST      ENTER TOGGLE      ESC BACK", 640, 590, 13, render.Fade(render.Dim, 0.8), false)
}

func onOff(v bool) string {
	if v {
		return "ON"
	}
	return "OFF"
}

func (a *App) updateScores() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		a.scene = sceneMenu
	}
}

func (a *App) drawScores(screen *ebiten.Image) {
	r := a.renderer
	r.DrawBackground(screen)
	r.DrawVignette(screen)
	r.OverlayDark(screen, 0.35)
	r.Panel(screen, 300, 90, 680, 540, render.Fade(render.Amber, 0.45))
	r.GlowTextCenter(screen, "HIGH SCORES", 640, 118, 36, render.White, render.Amber, true)
	r.TextCenter(screen, "LOCAL LEADERBOARD", 640, 164, 12, render.Fade(render.Dim, 0.8), false)

	r.Text(screen, "#", 340, 204, 12, render.Fade(render.Dim, 0.8), true)
	r.Text(screen, "CALLSIGN", 386, 204, 12, render.Fade(render.Dim, 0.8), true)
	r.TextRight(screen, "SCORE", 760, 204, 12, render.Fade(render.Dim, 0.8), true)
	r.TextRight(screen, "WAVE", 850, 204, 12, render.Fade(render.Dim, 0.8), true)
	r.TextRight(screen, "DATE", 940, 204, 12, render.Fade(render.Dim, 0.8), true)
	vector.StrokeLine(screen, 340, 226, 940, 226, 1, render.Fade(render.Cyan, 0.25), true)

	scores := a.store.Data().Scores
	if len(scores) == 0 {
		r.GlowTextCenter(screen, "NO RUNS RECORDED", 640, 320, 26, render.Fade(render.Dim, 0.9), render.Purple, true)
		r.TextCenter(screen, "THE VOID IS WAITING", 640, 362, 14, render.Fade(render.Dim, 0.55), false)
	} else {
		for i, entry := range scores {
			y := 252.0 + float64(i)*30
			clr := render.White
			if i == 0 {
				clr = render.Amber
			} else if i > 2 {
				clr = render.Fade(render.Dim, 0.9)
			}
			r.Text(screen, fmt.Sprintf("%02d", i+1), 340, y, 16, clr, true)
			r.Text(screen, entry.Name, 386, y, 16, clr, true)
			r.TextRight(screen, fmt.Sprintf("%07d", entry.Score), 760, y, 16, clr, true)
			r.TextRight(screen, fmt.Sprintf("%02d", entry.Wave), 850, y, 16, clr, false)
			r.TextRight(screen, entry.Date, 940, y, 13, render.Fade(clr, 0.7), false)
		}
	}
	r.DrawFooter(screen, "ESC / ENTER TO RETURN")
}

func (a *App) updateHelp() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) ||
		inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		a.scene = sceneMenu
	}
}

func (a *App) drawHelp(screen *ebiten.Image) {
	r := a.renderer
	r.DrawBackground(screen)
	r.DrawVignette(screen)
	r.OverlayDark(screen, 0.35)
	r.Panel(screen, 260, 90, 760, 540, render.Fade(render.Cyan, 0.5))
	r.GlowTextCenter(screen, "FLIGHT MANUAL", 640, 116, 34, render.White, render.Cyan, true)

	controls := [][2]string{
		{"MOVE", "WASD / ARROW KEYS"},
		{"AIM", "MOUSE"},
		{"FIRE", "LEFT MOUSE / SPACE"},
		{"DASH (INVULNERABLE)", "SHIFT / RIGHT MOUSE"},
		{"NOVA BLAST", "E (AT FULL ENERGY)"},
		{"SWITCH WEAPON", "1 / 2 / 3  ·  Q / TAB  ·  WHEEL"},
		{"PAUSE", "ESC / P"},
		{"MUTE", "M"},
		{"FULLSCREEN", "F"},
	}
	for i, row := range controls {
		y := 196.0 + float64(i)*34
		r.Text(screen, row[0], 304, y, 15, render.Fade(render.Dim, 0.95), true)
		r.TextRight(screen, row[1], 976, y, 15, render.White, false)
		if i < len(controls)-1 {
			vector.StrokeLine(screen, 304, float32(y+26), 976, float32(y+26), 1, render.Fade(render.Cyan, 0.08), false)
		}
	}

	r.Text(screen, "COMBAT TIPS", 304, 510, 13, render.Fade(render.Amber, 0.9), true)
	r.Text(screen, "Chain kills within four seconds to raise the multiplier up to x8.", 304, 532, 14, render.Fade(render.Dim, 0.95), false)
	r.Text(screen, "Dash through bullets — you are invulnerable for its duration.", 304, 554, 14, render.Fade(render.Dim, 0.95), false)
	r.Text(screen, "Weapon powerups unlock new guns; later pickups raise their level.", 304, 576, 14, render.Fade(render.Dim, 0.95), false)

	r.DrawFooter(screen, "ESC / ENTER TO RETURN")
}

func (a *App) updateGameOver() {
	if !a.saved {
		a.updateNameEntry()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.startRun()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		a.goMenu()
		return
	}
	if a.mouseClickedIn(470, 590, 160, 46) {
		a.startRun()
		return
	}
	if a.mouseClickedIn(650, 590, 160, 46) {
		a.goMenu()
	}
}

func (a *App) updateNameEntry() {
	if inpututil.IsKeyJustPressed(ebiten.KeyLeft) {
		a.nameIndex = clampIndex(a.nameIndex-1, 3)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		a.nameIndex = clampIndex(a.nameIndex+1, 3)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		a.name[a.nameIndex] = cycleLetter(a.name[a.nameIndex], 1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		a.name[a.nameIndex] = cycleLetter(a.name[a.nameIndex], -1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
		if a.nameIndex > 0 {
			a.nameIndex--
		}
	}
	for _, key := range inpututil.AppendJustPressedKeys(nil) {
		name := ebiten.KeyName(key)
		if len(name) != 1 {
			continue
		}
		c := name[0]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		if c >= 'A' && c <= 'Z' {
			a.name[a.nameIndex] = c
			if a.nameIndex < 2 {
				a.nameIndex++
			}
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		a.saveScore()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		a.saved = true
	}
}

func (a *App) saveScore() {
	entry := storage.ScoreEntry{
		Name:  string(a.name[:]),
		Score: a.finalScore,
		Wave:  a.finalWave,
		Date:  time.Now().Format("2006-01-02"),
	}
	a.rank = a.store.AddScore(entry)
	_ = a.store.Save()
	a.saved = true
	a.best = a.store.Best()
	a.audio.Play(audio.Powerup, 0.8)
}

func cycleLetter(c byte, dir int) byte {
	if c < 'A' || c > 'Z' {
		c = 'A'
	}
	v := int(c-'A') + dir
	v = (v + 26) % 26
	return byte('A' + v)
}

func (a *App) drawGameOver(screen *ebiten.Image) {
	r := a.renderer
	r.OverlayDark(screen, 0.74)
	r.Panel(screen, 330, 70, 620, 580, render.Fade(render.Red, 0.55))

	r.GlowTextCenter(screen, "SHIP DESTROYED", 640, 96, 44, render.White, render.Red, true)

	sub := "RUN COMPLETE"
	subColor := render.Fade(render.Dim, 0.9)
	if !a.saved && a.qualified {
		sub = "NEW HIGH SCORE"
		subColor = render.Fade(render.Amber, 0.95)
	} else if a.saved && a.rank > 0 {
		sub = fmt.Sprintf("RANK #%02d RECORDED", a.rank)
		subColor = render.Fade(render.Green, 0.95)
	}
	r.TextCenter(screen, sub, 640, 156, 15, subColor, true)

	const x = 380.0
	r.StatRow(screen, x, 206, "SCORE", fmt.Sprintf("%07d", a.finalScore), render.White)
	r.StatRow(screen, x, 240, "BEST", fmt.Sprintf("%07d", a.best), render.Amber)
	r.StatRow(screen, x, 274, "WAVE REACHED", fmt.Sprintf("%02d", a.finalWave), render.Cyan)
	r.StatRow(screen, x, 308, "KILLS", fmt.Sprintf("%d", a.finalStats.Kills), render.White)
	r.StatRow(screen, x, 342, "ACCURACY", fmt.Sprintf("%d%%", int(a.finalStats.Accuracy()*100)), render.Cyan)
	r.StatRow(screen, x, 376, "TIME", formatTime(a.finalStats.Time), render.White)

	if !a.saved && a.qualified {
		r.TextCenter(screen, "ENTER CALLSIGN", 640, 428, 13, render.Fade(render.Dim, 0.9), true)
		for i := 0; i < 3; i++ {
			cx := 580.0 + float64(i)*60
			selected := i == a.nameIndex
			clr := render.Fade(render.Dim, 0.7)
			if selected {
				clr = render.Cyan
				r.DrawGlow(screen, cx, 476, 42, render.Fade(render.Cyan, 0.22))
			}
			r.TextCenter(screen, string(a.name[i]), cx, 454, 34, render.White, true)
			width := 34.0
			if selected {
				width = 40
			}
			vector.StrokeLine(screen, float32(cx-width/2), 496, float32(cx+width/2), 496, 2, clr, true)
		}
		r.TextCenter(screen, "ARROWS TO EDIT  ·  TYPE LETTERS  ·  ENTER TO SAVE", 640, 516, 12, render.Fade(render.Dim, 0.8), false)
		r.TextCenter(screen, "ESC TO SKIP", 640, 540, 11, render.Fade(render.Dim, 0.55), false)
	} else {
		a.drawGameOverButton(screen, 470, 590, 160, 46, "RETRY", a.reticle.X >= 470 && a.reticle.X <= 630 && a.reticle.Y >= 590 && a.reticle.Y <= 636)
		a.drawGameOverButton(screen, 650, 590, 160, 46, "MAIN MENU", a.reticle.X >= 650 && a.reticle.X <= 810 && a.reticle.Y >= 590 && a.reticle.Y <= 636)
		r.TextCenter(screen, "ENTER: RETRY      ESC: MENU", 640, 560, 12, render.Fade(render.Dim, 0.7), false)
	}
}

func (a *App) drawGameOverButton(screen *ebiten.Image, x, y, w, h float64, label string, hover bool) {
	clr := render.Fade(render.Dim, 0.5)
	if hover {
		clr = render.Fade(render.Cyan, 0.9)
		vector.DrawFilledRect(screen, float32(x), float32(y), float32(w), float32(h), render.Fade(render.Cyan, 0.08), false)
	}
	vector.StrokeRect(screen, float32(x), float32(y), float32(w), float32(h), 1.4, clr, true)
	a.renderer.TextCenter(screen, label, x+w/2, y+13, 17, render.White, true)
}

func formatTime(seconds float64) string {
	total := int(seconds + 0.5)
	if total < 0 {
		total = 0
	}
	return fmt.Sprintf("%dm %02ds", total/60, total%60)
}

func (a *App) drawToast(screen *ebiten.Image) {
	if a.toastMsg == "" {
		return
	}
	alpha := math.Min(1, a.toastTimer/0.4)
	w, _ := a.renderer.Measure(a.toastMsg, 14, true)
	width := w + 44
	x := 640 - width/2
	y := 646.0
	vector.DrawFilledRect(screen, float32(x), float32(y), float32(width), 30, render.Fade(render.Ink, 0.85*alpha), false)
	vector.StrokeRect(screen, float32(x), float32(y), float32(width), 30, 1, render.Fade(render.Cyan, 0.35*alpha), false)
	a.renderer.TextCenter(screen, a.toastMsg, 640, y+7, 14, render.Fade(render.White, alpha), true)
}
