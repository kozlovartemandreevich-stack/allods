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

type touchMode int

const (
	touchModeLMB touchMode = iota
	touchModeRMB
	touchModeCam
)

// mobileTouchState переводит нативные касания Android/iOS в appInput,
// удерживает последнюю позицию курсора (чтобы iOS не сбрасывал её в 0,0)
// и рисует компактную полупрозрачную панель быстрых кнопок поверх игры.
type mobileTouchState struct {
	mode          touchMode
	panelOpen     bool
	initialized   bool
	activeID      ebiten.TouchID
	hasActive     bool
	startX        int
	startY        int
	lastX         int
	lastY         int
	startTime     time.Time
	longFired     bool
	twoFinger     bool
	twoStartX     int
	twoStartY     int
	twoDragging   bool
	pendingKey    ebiten.Key
	pendingEsc    bool
	pendingEnter  bool
	pendingRMBRel bool
	winW, winH    int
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
	const bw, bh, gap, pad = 84, 38, 6, 10
	x := m.winW - bw - pad
	y := pad
	btns := []touchButton{
		{id: "toggle", label: "[ = ]", rect: image.Rect(m.winW-50-pad, y, m.winW-pad, y+34)},
	}
	if !m.panelOpen {
		return btns
	}
	y += 40
	modeLabel := "LMB"
	if m.mode == touchModeRMB {
		modeLabel = "RMB"
	} else if m.mode == touchModeCam {
		modeLabel = "CAM"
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

func (m *mobileTouchState) setCursor(in *appInput, x, y int) {
	if x < 1 {
		x = 1
	}
	if y < 1 {
		y = 1
	}
	if m.winW > 2 && x >= m.winW-1 {
		x = m.winW - 2
	}
	if m.winH > 2 && y >= m.winH-1 {
		y = m.winH - 2
	}
	m.lastX, m.lastY = x, y
	in.CursorX, in.CursorY = x, y
	in.Viewer.CursorX, in.Viewer.CursorY = x, y
}

// applyMobileTouch дополняет appInput событиями касаний на Android/iOS.
// На ПК ничего не меняет.
func applyMobileTouch(in *appInput, winW, winH int) {
	if !isMobileOS() {
		return
	}
	m := &mobileTouch
	if winW > 0 && winH > 0 {
		m.winW, m.winH = winW, winH
	}
	if !m.initialized {
		m.initialized = true
		m.panelOpen = true
		if m.winW > 0 && m.winH > 0 {
			m.lastX, m.lastY = m.winW/2, m.winH/2
		} else {
			m.lastX, m.lastY = 320, 240
		}
	}

	// КРИТИЧНО для iOS/Android: ebiten.CursorPosition() при отсутствии касаний
	// возвращает (0, 0), из-за чего курсор прилипает к верхнему краю экрана.
	// Всегда держим последнюю валидную позицию касания и обнуляем фантомную мышь.
	in.PrimaryPressed = false
	in.PrimaryReleased = false
	in.SecondaryPressed = false
	in.SecondaryReleased = false
	in.Viewer.PrimaryDown = false
	in.Viewer.SecondaryDown = false
	in.Viewer.MiddleDown = false
	m.setCursor(in, m.lastX, m.lastY)

	// Завершаем короткий правый клик на следующем тике
	if m.pendingRMBRel {
		m.pendingRMBRel = false
		in.SecondaryReleased = true
		in.Viewer.SecondaryDown = false
	}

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
				m.mode = (m.mode + 1) % 3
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

	// Жест двумя пальцами: перетаскивание карты (MiddleDown) или короткий тап = ПКМ
	if len(active) >= 2 {
		x0, y0 := ebiten.TouchPosition(active[0])
		x1, y1 := ebiten.TouchPosition(active[1])
		cx, cy := (x0+x1)/2, (y0+y1)/2
		if !m.twoFinger {
			m.twoFinger = true
			m.twoDragging = false
			m.twoStartX, m.twoStartY = cx, cy
			m.hasActive = false
			m.setCursor(in, cx, cy)
			return
		}
		m.setCursor(in, cx, cy)
		if math.Hypot(float64(cx-m.twoStartX), float64(cy-m.twoStartY)) > 10 {
			m.twoDragging = true
		}
		if m.twoDragging {
			in.Viewer.MiddleDown = true
		}
		return
	}
	if m.twoFinger {
		wasDrag := m.twoDragging
		m.twoFinger = false
		m.twoDragging = false
		if !wasDrag {
			// Короткий тап двумя пальцами -> правый клик
			m.setCursor(in, m.twoStartX, m.twoStartY)
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
			m.pendingRMBRel = true
		}
		return
	}

	// Начало касания одним пальцем
	if !m.hasActive && len(justPressed) == 1 {
		id := justPressed[0]
		tx, ty := ebiten.TouchPosition(id)
		m.activeID = id
		m.hasActive = true
		m.startX, m.startY = tx, ty
		m.startTime = time.Now()
		m.longFired = false
		m.setCursor(in, tx, ty)

		switch m.mode {
		case touchModeCam:
			in.Viewer.MiddleDown = true
		case touchModeRMB:
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
		default:
			in.PrimaryPressed = true
			in.Viewer.PrimaryDown = true
		}
		return
	}

	if m.hasActive {
		if inpututil.IsTouchJustReleased(m.activeID) {
			m.hasActive = false
			m.setCursor(in, m.lastX, m.lastY)
			if m.mode == touchModeCam {
				in.Viewer.MiddleDown = false
			} else if m.longFired || m.mode == touchModeRMB {
				in.SecondaryReleased = true
				in.Viewer.SecondaryDown = false
			} else {
				in.PrimaryReleased = true
				in.Viewer.PrimaryDown = false
			}
			m.longFired = false
			return
		}
		tx, ty := ebiten.TouchPosition(m.activeID)
		if tx > 0 || ty > 0 {
			m.setCursor(in, tx, ty)
		}

		if m.mode == touchModeCam {
			in.Viewer.MiddleDown = true
			return
		}

		// Долгое нажатие (>380мс без сдвига) -> правый клик
		dist := math.Hypot(float64(m.lastX-m.startX), float64(m.lastY-m.startY))
		if m.mode == touchModeLMB && !m.longFired && dist < 14 && time.Since(m.startTime) >= 380*time.Millisecond {
			m.longFired = true
			in.PrimaryReleased = true
			in.Viewer.PrimaryDown = false
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
		} else if m.mode == touchModeLMB && !m.longFired {
			in.Viewer.PrimaryDown = true
		} else {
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
		bg := color.RGBA{R: 22, G: 17, B: 13, A: 195}
		border := color.RGBA{R: 156, G: 116, B: 68, A: 230}
		if btn.id == "mode" && mobileTouch.mode == touchModeRMB {
			bg = color.RGBA{R: 135, G: 44, B: 20, A: 215}
			border = color.RGBA{R: 245, G: 180, B: 100, A: 245}
		} else if btn.id == "mode" && mobileTouch.mode == touchModeCam {
			bg = color.RGBA{R: 28, G: 84, B: 120, A: 215}
			border = color.RGBA{R: 130, G: 200, B: 245, A: 245}
		}
		x, y := float32(btn.rect.Min.X), float32(btn.rect.Min.Y)
		w, h := float32(btn.rect.Dx()), float32(btn.rect.Dy())
		vector.DrawFilledRect(screen, x, y, w, h, bg, false)
		vector.StrokeRect(screen, x, y, w, h, 1.5, border, false)
		ebitenutil.DebugPrintAt(screen, btn.label, btn.rect.Min.X+12, btn.rect.Min.Y+11)
	}
}
