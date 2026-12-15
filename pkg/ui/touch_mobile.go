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
	touchModeSel touchMode = iota // Выбор / рамка (долгое нажатие или 2 пальца = идти/атаковать)
	touchModeGo                   // Каждый тап по карте = идти / атаковать (ПКМ)
	touchModeCam                  // Перетаскивание 1 пальцем двигает камеру
)

// mobileTouchState реализует прямое сенсорное управление на iOS/Android:
// - полностью скрывает курсор мыши и удерживает координаты последней точки касания;
// - рисует компактную горизонтальную панель в левом верхнем углу (не перекрывая правый HUD игры);
// - нажатия по правой панели HUD всегда работают как прямой клик (LMB) даже в режиме GO/CAM.
type mobileTouchState struct {
	mode          touchMode
	panelOpen     bool
	initialized   bool
	activeID      ebiten.TouchID
	hasActive     bool
	activeOnHUD   bool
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
	pendingEsc    bool
	pendingPause  bool
	pendingInv    bool
	pendingBook   bool
	pendingAll    bool
	pendingRMBRel bool
	isPaused      bool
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

// buttons располагает компактную панель в ЛЕВОМ ВЕРХНЕМ углу,
// чтобы никогда не перекрывать правую бронзовую панель интерфейса «Аллодов II».
func (m *mobileTouchState) buttons() []touchButton {
	if m.winW <= 0 || m.winH <= 0 {
		return nil
	}
	const bh, gap, padX, padY = 34, 6, 14, 12
	x := padX
	y := padY
	btns := []touchButton{
		{id: "toggle", label: "[=]", rect: image.Rect(x, y, x+42, y+bh)},
	}
	if !m.panelOpen {
		return btns
	}
	x += 42 + gap

	modeLabel := "SEL"
	if m.mode == touchModeGo {
		modeLabel = "GO!"
	} else if m.mode == touchModeCam {
		modeLabel = "CAM"
	}
	pauseLabel := "PAUSE"
	if m.isPaused {
		pauseLabel = "PLAY>"
	}
	items := []struct {
		id, label string
		w         int
	}{
		{"pause", pauseLabel, 64},
		{"mode", modeLabel, 54},
		{"all", "ALL", 46},
		{"inv", "INV", 46},
		{"magic", "MAG", 46},
		{"menu", "MENU", 54},
	}
	for _, it := range items {
		btns = append(btns, touchButton{
			id:    it.id,
			label: it.label,
			rect:  image.Rect(x, y, x+it.w, y+bh),
		})
		x += it.w + gap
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

// isRightHUD проверяет, попал ли тап в правую оригинальную панель «Аллодов II»
// (миникарта, портрет, кнопки приказов) — там всегда нужен прямой клик (LMB).
func (m *mobileTouchState) isRightHUD(x int) bool {
	return m.winW > 300 && x >= m.winW-180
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

	// Убираем фантомную мышь iOS (0,0) и держим последнюю позицию касания
	in.PrimaryPressed = false
	in.PrimaryReleased = false
	in.SecondaryPressed = false
	in.SecondaryReleased = false
	in.Viewer.PrimaryDown = false
	in.Viewer.SecondaryDown = false
	in.Viewer.MiddleDown = false
	m.setCursor(in, m.lastX, m.lastY)

	if m.pendingRMBRel {
		m.pendingRMBRel = false
		in.SecondaryReleased = true
		in.Viewer.SecondaryDown = false
	}

	if m.pendingEsc {
		in.Escape = true
		in.AnyKey = true
		m.pendingEsc = false
	}
	if m.pendingPause {
		in.Pause = true
		in.AnyKey = true
		m.pendingPause = false
	}
	if m.pendingInv {
		in.Inventory = true
		in.AnyKey = true
		m.pendingInv = false
	}
	if m.pendingBook {
		in.Book = true
		in.AnyKey = true
		m.pendingBook = false
	}
	if m.pendingAll {
		in.SelectAll = true
		in.AnyKey = true
		m.pendingAll = false
	}

	justPressed := inpututil.AppendJustPressedTouchIDs(nil)
	active := ebiten.AppendTouchIDs(nil)

	// Проверка нажатия верхней тач-панели
	for _, id := range justPressed {
		tx, ty := ebiten.TouchPosition(id)
		if btnID, ok := m.hitButton(tx, ty); ok {
			switch btnID {
			case "toggle":
				m.panelOpen = !m.panelOpen
			case "mode":
				m.mode = (m.mode + 1) % 3
			case "pause":
				m.pendingPause = true
			case "all":
				m.pendingAll = true
			case "menu":
				m.pendingEsc = true
			case "inv":
				m.pendingInv = true
			case "magic":
				m.pendingBook = true
			}
			return
		}
	}

	// Жест двумя пальцами: сдвиг > 10px = перетаскивание карты, короткий тап = ПКМ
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
		m.activeOnHUD = m.isRightHUD(tx)
		m.startX, m.startY = tx, ty
		m.startTime = time.Now()
		m.longFired = false
		m.setCursor(in, tx, ty)

		if m.activeOnHUD {
			in.PrimaryPressed = true
			in.Viewer.PrimaryDown = true
			return
		}

		switch m.mode {
		case touchModeCam:
			in.Viewer.MiddleDown = true
		case touchModeGo:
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
			wasHUD := m.activeOnHUD
			m.hasActive = false
			m.activeOnHUD = false
			m.setCursor(in, m.lastX, m.lastY)
			if wasHUD {
				in.PrimaryReleased = true
				in.Viewer.PrimaryDown = false
			} else if m.mode == touchModeCam {
				in.Viewer.MiddleDown = false
			} else if m.longFired || m.mode == touchModeGo {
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

		if m.activeOnHUD {
			in.Viewer.PrimaryDown = true
			return
		}
		if m.mode == touchModeCam {
			in.Viewer.MiddleDown = true
			return
		}

		// Долгое нажатие (>340мс без сдвига) -> ПКМ (идти / атаковать)
		dist := math.Hypot(float64(m.lastX-m.startX), float64(m.lastY-m.startY))
		if m.mode == touchModeSel && !m.longFired && dist < 14 && time.Since(m.startTime) >= 340*time.Millisecond {
			m.longFired = true
			in.PrimaryReleased = true
			in.Viewer.PrimaryDown = false
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
		} else if m.mode == touchModeSel && !m.longFired {
			in.Viewer.PrimaryDown = true
		} else {
			in.Viewer.SecondaryDown = true
		}
	}
}

// drawMobileTouchOverlay рисует компактную полупрозрачную панель в левом верхнем углу.
func drawMobileTouchOverlay(screen *ebiten.Image, paused bool) {
	if !isMobileOS() || screen == nil {
		return
	}
	b := screen.Bounds()
	mobileTouch.winW, mobileTouch.winH = b.Dx(), b.Dy()
	mobileTouch.isPaused = paused
	for _, btn := range mobileTouch.buttons() {
		bg := color.RGBA{R: 20, G: 16, B: 12, A: 200}
		border := color.RGBA{R: 166, G: 124, B: 72, A: 235}
		if btn.id == "pause" && paused {
			bg = color.RGBA{R: 175, G: 110, B: 18, A: 235}
			border = color.RGBA{R: 255, G: 225, B: 120, A: 255}
		} else if btn.id == "mode" && mobileTouch.mode == touchModeGo {
			bg = color.RGBA{R: 140, G: 44, B: 20, A: 225}
			border = color.RGBA{R: 250, G: 185, B: 100, A: 250}
		} else if btn.id == "mode" && mobileTouch.mode == touchModeCam {
			bg = color.RGBA{R: 24, G: 90, B: 130, A: 225}
			border = color.RGBA{R: 130, G: 210, B: 250, A: 250}
		}
		x, y := float32(btn.rect.Min.X), float32(btn.rect.Min.Y)
		w, h := float32(btn.rect.Dx()), float32(btn.rect.Dy())
		vector.DrawFilledRect(screen, x, y, w, h, bg, false)
		vector.StrokeRect(screen, x, y, w, h, 1.5, border, false)
		ebitenutil.DebugPrintAt(screen, btn.label, btn.rect.Min.X+10, btn.rect.Min.Y+9)
	}
}
