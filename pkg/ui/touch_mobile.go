package ui

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// mobileTouchState переводит нативные касания Android/iOS в appInput
// и рисует компактную полупрозрачную панель быстрых кнопок поверх игры.
type mobileTouchState struct {
	rightMode    bool
	panelOpen    bool
	initialized  bool
	activeID     ebiten.TouchID
	hasActive    bool
	startX       int
	startY       int
	lastX        int
	lastY        int
	startTime    time.Time
	longFired    bool
	twoFingerSeq bool
	pendingKey   ebiten.Key
	pendingEsc   bool
	pendingEnter bool
	winW, winH   int
}

var mobileTouch mobileTouchState

type touchButton struct {
	id    string
	label string
	rect  image.Rectangle
}

func isMobileOS() bool {
	return runtime.GOOS == "android" || runtime.GOOS == "ios"
}

func (m *mobileTouchState) buttons() []touchButton {
	if m.winW <= 0 || m.winH <= 0 {
		return nil
	}
	const bw, bh, gap, pad = 74, 34, 6, 8
	x := m.winW - bw - pad
	y := pad
	btns := []touchButton{
		{id: "toggle", label: "[=]", rect: image.Rect(m.winW-44-pad, y, m.winW-pad, y+30)},
	}
	if !m.panelOpen {
		return btns
	}
	y += 36
	modeLabel := "LMB"
	if m.rightMode {
		modeLabel = "RMB"
	}
	items := []struct{ id, label string }{
		{"mode", modeLabel},
		{"pause", "PAUSE"},
		{"menu", "MENU"},
		{"inv", "INV (I)"},
		{"magic", "MAG (B)"},
		{"enter", "ENTER"},
	}
	for _, it := range items {
		btns = append(btns, touchButton{
			id:    it.id,
			label: it.label,
			rect:  image.Rect(x, y, x+bw, y+bh),
		})
		y += bh + gap
	}
	return btns
}

func (m *mobileTouchState) hitButton(x, y int) (string, bool) {
	pt := image.Pt(x, y)
	for _, b := range m.buttons() {
		if pt.In(b.rect) {
			return b.id, true
		}
	}
	return "", false
}

// applyMobileTouch дополняет appInput событиями касаний на Android/iOS.
// На ПК при отсутствии касаний не изменяет ввод.
func applyMobileTouch(in *appInput, winW, winH int) {
	if !isMobileOS() {
		return
	}
	m := &mobileTouch
	if !m.initialized {
		m.initialized = true
		m.panelOpen = true
	}
	m.winW, m.winH = winW, winH

	// Применяем отложенную виртуальную клавишу
	if m.pendingEsc {
		in.Escape = true
		in.AnyKey = true
		m.pendingEsc = false
	}
	if m.pendingEnter {
		in.Enter = true
		in.AnyKey = true
		m.pendingEnter = false
	}
	if m.pendingKey != 0 {
		in.Keys = append(in.Keys, m.pendingKey)
		in.AnyKey = true
		m.pendingKey = 0
	}

	justPressed := inpututil.AppendJustPressedTouchIDs(nil)
	active := ebiten.AppendTouchIDs(nil)

	// Проверка нажатия экранных кнопок
	for _, id := range justPressed {
		tx, ty := ebiten.TouchPosition(id)
		if btnID, ok := m.hitButton(tx, ty); ok {
			switch btnID {
			case "toggle":
				m.panelOpen = !m.panelOpen
			case "mode":
				m.rightMode = !m.rightMode
			case "pause":
				m.pendingKey = ebiten.KeySpace
			case "menu":
				m.pendingEsc = true
			case "inv":
				m.pendingKey = ebiten.KeyI
			case "magic":
				m.pendingKey = ebiten.KeyB
			case "enter":
				m.pendingEnter = true
			}
			return
		}
	}

	// Тап двумя пальцами -> правый клик в точке первого пальца
	if len(active) >= 2 && !m.twoFingerSeq {
		m.twoFingerSeq = true
		tx, ty := ebiten.TouchPosition(active[0])
		m.lastX, m.lastY = tx, ty
		in.CursorX, in.CursorY = tx, ty
		in.Viewer.CursorX, in.Viewer.CursorY = tx, ty
		in.SecondaryPressed = true
		in.Viewer.SecondaryDown = true
		m.hasActive = false
		return
	}
	if m.twoFingerSeq && len(active) == 0 {
		m.twoFingerSeq = false
		in.CursorX, in.CursorY = m.lastX, m.lastY
		in.Viewer.CursorX, in.Viewer.CursorY = m.lastX, m.lastY
		in.SecondaryReleased = true
		in.Viewer.SecondaryDown = false
		return
	}

	// Начало касания одним пальцем
	if !m.hasActive && len(justPressed) == 1 {
		id := justPressed[0]
		tx, ty := ebiten.TouchPosition(id)
		m.activeID = id
		m.hasActive = true
		m.startX, m.startY = tx, ty
		m.lastX, m.lastY = tx, ty
		m.startTime = time.Now()
		m.longFired = false

		in.CursorX, in.CursorY = tx, ty
		in.Viewer.CursorX, in.Viewer.CursorY = tx, ty
		if m.rightMode {
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
		} else {
			in.PrimaryPressed = true
			in.Viewer.PrimaryDown = true
		}
		return
	}

	if m.hasActive {
		if inpututil.IsTouchJustReleased(m.activeID) {
			m.hasActive = false
			in.CursorX, in.CursorY = m.lastX, m.lastY
			in.Viewer.CursorX, in.Viewer.CursorY = m.lastX, m.lastY
			if m.longFired || m.rightMode {
				in.SecondaryReleased = true
				in.Viewer.SecondaryDown = false
			} else {
				in.PrimaryReleased = true
				in.Viewer.PrimaryDown = false
			}
			m.longFired = false
			return
		}
		// Удержание / перетаскивание
		tx, ty := ebiten.TouchPosition(m.activeID)
		if tx != 0 || ty != 0 {
			m.lastX, m.lastY = tx, ty
		}
		in.CursorX, in.CursorY = m.lastX, m.lastY
		in.Viewer.CursorX, in.Viewer.CursorY = m.lastX, m.lastY

		// Долгое нажатие (>380мс без сдвига) -> правый клик
		dist := math.Hypot(float64(m.lastX-m.startX), float64(m.lastY-m.startY))
		if !m.rightMode && !m.longFired && dist < 14 && time.Since(m.startTime) >= 380*time.Millisecond {
			m.longFired = true
			in.PrimaryReleased = true
			in.Viewer.PrimaryDown = false
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
		} else if !m.rightMode && !m.longFired {
			in.Viewer.PrimaryDown = true
		} else if m.rightMode || m.longFired {
			in.Viewer.SecondaryDown = true
		}
	}
}

// drawMobileTouchOverlay рисует компактную полупрозрачную панель кнопок на Android/iOS.
func drawMobileTouchOverlay(screen *ebiten.Image) {
	if !isMobileOS() || screen == nil {
		return
	}
	b := screen.Bounds()
	mobileTouch.winW, mobileTouch.winH = b.Dx(), b.Dy()
	for _, btn := range mobileTouch.buttons() {
		bg := color.RGBA{R: 22, G: 17, B: 13, A: 185}
		border := color.RGBA{R: 156, G: 116, B: 68, A: 220}
		if btn.id == "mode" && mobileTouch.rightMode {
			bg = color.RGBA{R: 130, G: 46, B: 22, A: 210}
			border = color.RGBA{R: 240, G: 177, B: 100, A: 240}
		}
		x, y := float32(btn.rect.Min.X), float32(btn.rect.Min.Y)
		w, h := float32(btn.rect.Dx()), float32(btn.rect.Dy())
		vector.DrawFilledRect(screen, x, y, w, h, bg, false)
		vector.StrokeRect(screen, x, y, w, h, 1.5, border, false)
		ebitenutil.DebugPrintAt(screen, btn.label, btn.rect.Min.X+10, btn.rect.Min.Y+9)
	}
}
