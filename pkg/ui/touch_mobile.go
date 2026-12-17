package ui

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"againrom/pkg/sim"
)

type touchMode int

const (
	touchModeSel touchMode = iota // Выбор / рамка (долгое нажатие или 2 пальца = идти/атаковать)
	touchModeGo                   // Каждый тап по карте = идти / атаковать (ПКМ)
	touchModeCam                  // Перетаскивание 1 пальцем двигает камеру
)

type singleTouchPhase int

const (
	singlePending singleTouchPhase = iota // Палец коснулся карты: ждём сдвиг (камера) или удержание (выделение рамкой)
	singlePan                             // Сразу потянули -> плавное движение экрана (камеры) с инерцией
	singleSelect                          // Удержали >= 280мс -> выделение персонажей рамкой (LMB зажат)
)

// mobileTouchState реализует прямое сенсорное управление на iOS/Android
// с аутентичной кованой бронзово-золотой панелью в стиле «Аллодов II».
type mobileTouchState struct {
	mode          touchMode
	singlePhase   singleTouchPhase
	panelOpen     bool
	initialized   bool
	inMission     bool
	activeID          ebiten.TouchID
	hasActive         bool
	activeOnHUD       bool
	activeOnSpellbook bool
	startX        int
	startY        int
	lastX         int
	lastY         int
	startTime     time.Time
	longFired     bool
	twoFinger     bool
	twoStartX     int
	twoStartY     int
	twoPrevX      int
	twoPrevY      int
	twoPrevDist   float64
	twoDragging   bool
	panVelX       float64
	panVelY       float64
	panCoastX     float64
	panCoastY     float64
	panCoasting   bool
	pendingEsc    bool
	pendingPause  bool
	pendingInv    bool
	pendingBook   bool
	pendingAll    bool
	pendingLMBRel bool
	pendingRMBRel bool
	isPaused      bool
	winW, winH    int
}

// ResetMobileTouch сбрасывает все незавершённые жесты (вызывается при сворачивании приложения).
func ResetMobileTouch() {
	mobileTouch.hasActive = false
	mobileTouch.activeOnHUD = false
	mobileTouch.activeOnSpellbook = false
	mobileTouch.singlePhase = singlePending
	mobileTouch.longFired = false
	mobileTouch.twoFinger = false
	mobileTouch.twoDragging = false
	mobileTouch.panCoasting = false
	mobileTouch.panVelX = 0
	mobileTouch.panVelY = 0
	mobileTouch.pendingLMBRel = false
	mobileTouch.pendingRMBRel = false
}

var mobileTouch mobileTouchState

type touchButton struct {
	id    string
	rect  image.Rectangle
	round bool
}

func isMobileOS() bool {
	return runtime.GOOS == "android" || runtime.GOOS == "ios"
}

func (m *mobileTouchState) uiScale() float64 {
	if m.winW <= 0 {
		return 1
	}
	s := float64(m.winW) / 1100.0
	if s < 1 {
		return 1
	}
	if s > 2.5 {
		return 2.5
	}
	return s
}

// buttons располагает компактную резную панель в левом верхнем углу
// и отдельную круглую кнопку активной паузы в левом нижнем углу (всегда под большой палец).
func (m *mobileTouchState) buttons() []touchButton {
	if m.winW <= 0 || m.winH <= 0 {
		return nil
	}
	sc := m.uiScale()
	sz := int(math.Round(40 * sc))
	tw := int(math.Round(32 * sc))
	gap := int(math.Round(6 * sc))
	padX := int(math.Round(14 * sc))
	padY := int(math.Round(12 * sc))
	x := padX
	y := padY

	if !m.inMission {
		return []touchButton{
			{id: "menu", rect: image.Rect(x, y, x+sz, y+sz)},
		}
	}

	// Круглые кнопки активной паузы и автоатаки в левом нижнем углу — доступны всегда на миссии
	// (даже если верхняя панель свёрнута), приподняты выше нижней панели инвентаря/книги заклинаний (~19% высоты).
	pauseSz := int(math.Round(56 * sc))
	medGap := int(math.Round(12 * sc))
	px := int(math.Round(20 * sc))
	bottomReserve := int(math.Round(float64(m.winH) * 0.22))
	if minRes := int(math.Round(120 * sc)); bottomReserve < minRes {
		bottomReserve = minRes
	}
	py := m.winH - pauseSz - bottomReserve
	if py < padY+sz+gap {
		py = padY + sz + gap
	}
	ax := px + pauseSz + medGap
	btns := []touchButton{
		{id: "pause", rect: image.Rect(px, py, px+pauseSz, py+pauseSz), round: true},
		{id: "auto", rect: image.Rect(ax, py, ax+pauseSz, py+pauseSz), round: true},
		{id: "toggle", rect: image.Rect(x, y, x+tw, y+sz)},
	}
	if !m.panelOpen {
		return btns
	}
	x += tw + gap
	for _, id := range []string{"mode", "all", "inv", "magic", "menu"} {
		btns = append(btns, touchButton{
			id:   id,
			rect: image.Rect(x, y, x+sz, y+sz),
		})
		x += sz + gap
	}
	return btns
}

func (m *mobileTouchState) hitButton(x, y int) (string, bool) {
	pt := image.Pt(x, y)
	for _, b := range m.buttons() {
		if b.round {
			cx := float64(b.rect.Min.X+b.rect.Max.X) * 0.5
			cy := float64(b.rect.Min.Y+b.rect.Max.Y) * 0.5
			r := float64(b.rect.Dx())*0.5 + 4
			dx, dy := float64(x)-cx, float64(y)-cy
			if dx*dx+dy*dy <= r*r {
				return b.id, true
			}
			continue
		}
		if pt.In(b.rect) {
			return b.id, true
		}
	}
	return "", false
}

// isRightHUD проверяет, попал ли тап в правую оригинальную панель «Аллодов II»
// (миникарта, портрет, кнопки приказов) — там всегда нужен прямой клик (LMB).
func (m *mobileTouchState) isRightHUD(x int) bool {
	hudW := int(math.Round(180 * m.uiScale()))
	return m.inMission && m.winW > hudW*2 && x >= m.winW-hudW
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
func applyMobileTouch(in *appInput, winW, winH int, onSpellbook func(x, y int) bool) {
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

	if m.pendingLMBRel {
		m.pendingLMBRel = false
		in.PrimaryReleased = true
		in.Viewer.PrimaryDown = false
	}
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

	// Проверка нажатия кованой тач-панели
	for _, id := range justPressed {
		tx, ty := ebiten.TouchPosition(id)
		if btnID, ok := m.hitButton(tx, ty); ok {
			switch btnID {
			case "toggle":
				m.panelOpen = !m.panelOpen
			case "mode":
				m.mode = (m.mode + 1) % 3
			case "auto":
				sim.SetAutoAttackVisible(!sim.AutoAttackVisible())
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

	// Жест двумя пальцами на миссии:
	// - разведение/сведение пальцев -> плавный Pinch-to-Zoom (WheelY)
	// - сдвиг > 10pt -> плавное перетаскивание камеры с инерцией (MiddleDown)
	// - короткий тап без сдвига -> ПКМ (идти / атаковать)
	if m.inMission && len(active) >= 2 {
		m.panCoasting = false
		x0, y0 := ebiten.TouchPosition(active[0])
		x1, y1 := ebiten.TouchPosition(active[1])
		cx, cy := (x0+x1)/2, (y0+y1)/2
		dist := math.Hypot(float64(x1-x0), float64(y1-y0))
		if !m.twoFinger {
			m.twoFinger = true
			m.twoDragging = false
			m.twoStartX, m.twoStartY = cx, cy
			m.twoPrevX, m.twoPrevY = cx, cy
			m.twoPrevDist = dist
			m.panVelX, m.panVelY = 0, 0
			m.hasActive = false
			m.setCursor(in, cx, cy)
			return
		}
		sc := m.uiScale()
		// Pinch-to-Zoom
		dd := dist - m.twoPrevDist
		if math.Abs(dd) >= 18*sc {
			step := dd / (36 * sc)
			if step > 1.5 {
				step = 1.5
			} else if step < -1.5 {
				step = -1.5
			}
			in.WheelY = step
			in.Viewer.WheelY = step
			m.twoPrevDist = dist
			m.twoDragging = true
		}
		// Сглаженная скорость для инерции камеры
		dx, dy := float64(cx-m.twoPrevX), float64(cy-m.twoPrevY)
		m.panVelX = m.panVelX*0.55 + dx*0.45
		m.panVelY = m.panVelY*0.55 + dy*0.45
		m.twoPrevX, m.twoPrevY = cx, cy
		m.setCursor(in, cx, cy)
		if math.Hypot(float64(cx-m.twoStartX), float64(cy-m.twoStartY)) > 10*sc {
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
		} else if math.Hypot(m.panVelX, m.panVelY) > 1.5 {
			// Запускаем плавное докатывание камеры по инерции
			m.panCoasting = true
			m.panCoastX = float64(m.lastX)
			m.panCoastY = float64(m.lastY)
		}
		return
	}

	// Плавная инерция камеры после отпускания 2 пальцев (если новых касаний нет)
	if m.panCoasting {
		if len(active) > 0 || len(justPressed) > 0 {
			m.panCoasting = false
			m.panVelX, m.panVelY = 0, 0
		} else {
			m.panVelX *= 0.86
			m.panVelY *= 0.86
			if math.Hypot(m.panVelX, m.panVelY) < 0.45 {
				m.panCoasting = false
				m.panVelX, m.panVelY = 0, 0
			} else {
				m.panCoastX += m.panVelX
				m.panCoastY += m.panVelY
				m.setCursor(in, int(math.Round(m.panCoastX)), int(math.Round(m.panCoastY)))
				in.Viewer.MiddleDown = true
				return
			}
		}
	}

	// Начало касания одним пальцем
	if !m.hasActive && len(justPressed) >= 1 {
		id := justPressed[0]
		tx, ty := ebiten.TouchPosition(id)
		onBook := m.inMission && onSpellbook != nil && onSpellbook(tx, ty)
		onHUD := !m.inMission || m.isRightHUD(tx)
		m.setCursor(in, tx, ty)

		// Если быстрый тап уже завершился в этом же кадре (или палец исчез из active),
		// не залипаем в hasActive=true — отпускаем кнопку на следующем тике.
		instantRelease := inpututil.IsTouchJustReleased(id) || !slices.Contains(active, id)
		if !instantRelease {
			m.activeID = id
			m.hasActive = true
			m.activeOnHUD = onHUD
			m.activeOnSpellbook = onBook
			m.singlePhase = singlePending
			m.startX, m.startY = tx, ty
			m.startTime = time.Now()
			m.longFired = false
			m.panVelX, m.panVelY = 0, 0
		}

		// Книга заклинаний: короткий тап = выбрать заклинание (ЛКМ),
		// долгое удержание (>= 320мс) = включить/выключить автокаст (ПКМ, появляется золотая рамка).
		if onBook {
			if instantRelease {
				in.PrimaryPressed = true
				in.Viewer.PrimaryDown = true
				m.pendingLMBRel = true
			}
			return
		}

		if onHUD {
			in.PrimaryPressed = true
			in.Viewer.PrimaryDown = true
			if instantRelease {
				m.pendingLMBRel = true
			}
			return
		}

		switch m.mode {
		case touchModeCam:
			m.singlePhase = singlePan
			in.Viewer.MiddleDown = !instantRelease
		case touchModeGo:
			in.SecondaryPressed = true
			in.Viewer.SecondaryDown = true
			if instantRelease {
				m.pendingRMBRel = true
			}
		default:
			// В основном режиме:
			// - быстрый тап -> клик ЛКМ (выбрать персонажа)
			// - сразу повести пальцем -> двигать экран (камеру)
			// - долго держать (>= 280мс) и вести -> выделение персонажей рамкой
			if instantRelease {
				in.PrimaryPressed = true
				in.Viewer.PrimaryDown = true
				m.pendingLMBRel = true
			}
		}
		return
	}

	if m.hasActive {
		// Защита от залипания при системных жестах iPadOS (свайп уведомлений/Home Bar):
		// если activeID пропал из active даже без IsTouchJustReleased — принудительно отпускаем!
		if inpututil.IsTouchJustReleased(m.activeID) || !slices.Contains(active, m.activeID) {
			wasHUD := m.activeOnHUD
			wasBook := m.activeOnSpellbook
			wasLong := m.longFired
			phase := m.singlePhase
			m.hasActive = false
			m.activeOnHUD = false
			m.activeOnSpellbook = false
			m.singlePhase = singlePending
			m.setCursor(in, m.lastX, m.lastY)
			if wasBook {
				if !wasLong {
					// Короткий тап по заклинанию -> выбрать для ручного каста (ЛКМ)
					m.setCursor(in, m.startX, m.startY)
					in.PrimaryPressed = true
					in.Viewer.PrimaryDown = true
					m.pendingLMBRel = true
				}
			} else if wasHUD {
				in.PrimaryReleased = true
				in.Viewer.PrimaryDown = false
			} else if m.mode == touchModeCam || phase == singlePan {
				in.Viewer.MiddleDown = false
				if math.Hypot(m.panVelX, m.panVelY) > 1.5 {
					m.panCoasting = true
					m.panCoastX = float64(m.lastX)
					m.panCoastY = float64(m.lastY)
				}
			} else if m.mode == touchModeGo {
				in.SecondaryReleased = true
				in.Viewer.SecondaryDown = false
			} else if phase == singleSelect {
				in.PrimaryReleased = true
				in.Viewer.PrimaryDown = false
			} else {
				// Короткий тап по карте -> обычный клик ЛКМ (выбрать юнита)
				m.setCursor(in, m.startX, m.startY)
				in.PrimaryPressed = true
				in.Viewer.PrimaryDown = true
				m.pendingLMBRel = true
			}
			m.longFired = false
			return
		}
		prevX, prevY := m.lastX, m.lastY
		tx, ty := ebiten.TouchPosition(m.activeID)
		if tx > 0 || ty > 0 {
			m.setCursor(in, tx, ty)
		}

		if m.activeOnSpellbook {
			// Долгое нажатие на заклинание (>= 320мс без сильного сдвига) -> ПКМ (вкл/выкл автокаст)
			dist := math.Hypot(float64(m.lastX-m.startX), float64(m.lastY-m.startY))
			if !m.longFired && dist < 18*m.uiScale() && time.Since(m.startTime) >= 320*time.Millisecond {
				m.longFired = true
				m.setCursor(in, m.startX, m.startY)
				in.SecondaryPressed = true
				in.Viewer.SecondaryDown = true
				m.pendingRMBRel = true
			}
			return
		}
		if m.activeOnHUD {
			in.Viewer.PrimaryDown = true
			return
		}
		if m.mode == touchModeCam {
			dx, dy := float64(m.lastX-prevX), float64(m.lastY-prevY)
			m.panVelX = m.panVelX*0.55 + dx*0.45
			m.panVelY = m.panVelY*0.55 + dy*0.45
			in.Viewer.MiddleDown = true
			return
		}
		if m.mode == touchModeGo {
			in.Viewer.SecondaryDown = true
			return
		}

		// Основной режим (touchModeSel):
		// 1) Сразу потянули (>= 10pt) -> двигаем экран (камеру)
		// 2) Удержали на месте (>= 280мс) -> включаем выделение персонажей рамкой (LMB зажат)
		sc := m.uiScale()
		dist := math.Hypot(float64(m.lastX-m.startX), float64(m.lastY-m.startY))
		switch m.singlePhase {
		case singlePending:
			if dist >= 10*sc {
				m.singlePhase = singlePan
				m.panVelX = float64(m.lastX - prevX)
				m.panVelY = float64(m.lastY - prevY)
				in.Viewer.MiddleDown = true
			} else if time.Since(m.startTime) >= 280*time.Millisecond {
				m.singlePhase = singleSelect
				m.longFired = true
				m.setCursor(in, m.startX, m.startY)
				in.PrimaryPressed = true
				in.Viewer.PrimaryDown = true
			}
		case singlePan:
			dx, dy := float64(m.lastX-prevX), float64(m.lastY-prevY)
			m.panVelX = m.panVelX*0.55 + dx*0.45
			m.panVelY = m.panVelY*0.55 + dy*0.45
			in.Viewer.MiddleDown = true
		case singleSelect:
			in.Viewer.PrimaryDown = true
		}
	}
}

// --- Аутентичная отрисовка бронзово-золотой фэнтезийной панели «Аллодов II» ---

var (
	allodsShadow    = color.RGBA{R: 12, G: 8, B: 6, A: 225}
	allodsObsidian  = color.RGBA{R: 34, G: 24, B: 18, A: 230}
	allodsInnerDark = color.RGBA{R: 22, G: 15, B: 11, A: 240}
	allodsBronze    = color.RGBA{R: 132, G: 94, B: 46, A: 255}
	allodsGoldHi    = color.RGBA{R: 224, G: 178, B: 96, A: 255}
	allodsGoldDim   = color.RGBA{R: 92, G: 62, B: 28, A: 255}
	allodsIconGold  = color.RGBA{R: 238, G: 202, B: 126, A: 255}
	allodsRubyBg    = color.RGBA{R: 108, G: 28, B: 18, A: 240}
	allodsRubyHi    = color.RGBA{R: 246, G: 162, B: 88, A: 255}
	allodsAmberBg   = color.RGBA{R: 142, G: 84, B: 16, A: 245}
	allodsAmberHi   = color.RGBA{R: 255, G: 226, B: 124, A: 255}
	allodsSapphBg   = color.RGBA{R: 24, G: 64, B: 106, A: 240}
	allodsSapphHi   = color.RGBA{R: 138, G: 210, B: 250, A: 255}
	allodsAmethyst  = color.RGBA{R: 86, G: 44, B: 124, A: 240}
)

func drawBevelPlate(screen *ebiten.Image, r image.Rectangle, fill, hi, lo color.RGBA) {
	x, y := float32(r.Min.X), float32(r.Min.Y)
	w, h := float32(r.Dx()), float32(r.Dy())

	// Внешняя тень
	vector.DrawFilledRect(screen, x+2, y+2, w, h, allodsShadow, false)
	// Основной фон
	vector.DrawFilledRect(screen, x, y, w, h, fill, false)
	// Внутренняя углублённая кайма
	vector.DrawFilledRect(screen, x+3, y+3, w-6, h-6, color.RGBA{
		R: uint8(max(0, int(fill.R)-10)),
		G: uint8(max(0, int(fill.G)-8)),
		B: uint8(max(0, int(fill.B)-6)),
		A: fill.A,
	}, false)

	// 3D-скос (верх + лево = золото, низ + право = тёмная бронза)
	vector.StrokeLine(screen, x, y+0.75, x+w, y+0.75, 1.5, hi, false)
	vector.StrokeLine(screen, x+0.75, y, x+0.75, y+h, 1.5, hi, false)
	vector.StrokeLine(screen, x, y+h-0.75, x+w, y+h-0.75, 1.5, lo, false)
	vector.StrokeLine(screen, x+w-0.75, y, x+w-0.75, y+h, 1.5, lo, false)

	// Тонкая внутренняя золотая окантовка
	vector.StrokeRect(screen, x+2.5, y+2.5, w-5, h-5, 1, allodsBronze, false)

	// 4 кованые золотые заклёпки по углам
	for _, p := range [][2]float32{{x + 3.5, y + 3.5}, {x + w - 3.5, y + 3.5}, {x + 3.5, y + h - 3.5}, {x + w - 3.5, y + h - 3.5}} {
		vector.DrawFilledCircle(screen, p[0], p[1], 1.4, hi, false)
	}
}

func drawTriangle(screen *ebiten.Image, x1, y1, x2, y2, x3, y3 float32, c color.RGBA) {
	var p vector.Path
	p.MoveTo(x1, y1)
	p.LineTo(x2, y2)
	p.LineTo(x3, y3)
	p.Close()
	vs, is := p.AppendVerticesAndIndicesForFilling(nil, nil)
	cr, cg, cb, ca := float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, float32(c.A)/255
	for i := range vs {
		vs[i].ColorR, vs[i].ColorG, vs[i].ColorB, vs[i].ColorA = cr, cg, cb, ca
	}
	screen.DrawTriangles(vs, is, getWhiteSubImage(), &ebiten.DrawTrianglesOptions{AntiAlias: true})
}

var (
	whiteSubOnce  sync.Once
	whiteSubImage *ebiten.Image
)

func getWhiteSubImage() *ebiten.Image {
	whiteSubOnce.Do(func() {
		img := ebiten.NewImage(3, 3)
		img.Fill(color.White)
		whiteSubImage = img.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
	})
	return whiteSubImage
}

func drawGlyph(screen *ebiten.Image, id string, r image.Rectangle, paused bool, mode touchMode, open bool) {
	cx := float32(r.Min.X+r.Max.X) * 0.5
	cy := float32(r.Min.Y+r.Max.Y) * 0.5
	s := float32(r.Dy()) / 40.0
	if s < 1 {
		s = 1
	}
	ink := allodsIconGold

	switch id {
	case "toggle":
		if open {
			drawTriangle(screen, cx-5*s, cy, cx+4*s, cy-6*s, cx+4*s, cy+6*s, ink)
		} else {
			drawTriangle(screen, cx+5*s, cy, cx-4*s, cy-6*s, cx-4*s, cy+6*s, ink)
		}
		vector.DrawFilledCircle(screen, cx, cy, 2*s, allodsAmethyst, true)

	case "pause":
		if paused {
			drawTriangle(screen, cx-5*s, cy-8*s, cx+8*s, cy, cx-5*s, cy+8*s, allodsAmberHi)
		} else {
			vector.DrawFilledRect(screen, cx-7*s, cy-8*s, 5*s, 16*s, ink, false)
			vector.DrawFilledRect(screen, cx+2*s, cy-8*s, 5*s, 16*s, ink, false)
		}

	case "mode":
		switch mode {
		case touchModeSel:
			vector.StrokeRect(screen, cx-9*s, cy-9*s, 18*s, 18*s, 1.8*s, ink, false)
			vector.DrawFilledCircle(screen, cx, cy, 3*s, ink, true)
		case touchModeGo:
			vector.StrokeLine(screen, cx-8*s, cy+8*s, cx+8*s, cy-8*s, 3.0*s, allodsRubyHi, true)
			vector.StrokeLine(screen, cx-6*s, cy+1*s, cx-1*s, cy+6*s, 2.5*s, ink, true)
			vector.DrawFilledCircle(screen, cx-8*s, cy+8*s, 2.4*s, ink, true)
		case touchModeCam:
			vector.StrokeLine(screen, cx-9*s, cy, cx+9*s, cy, 2.0*s, allodsSapphHi, true)
			vector.StrokeLine(screen, cx, cy-9*s, cx, cy+9*s, 2.0*s, allodsSapphHi, true)
			drawTriangle(screen, cx, cy-11*s, cx-3.5*s, cy-6*s, cx+3.5*s, cy-6*s, allodsSapphHi)
			drawTriangle(screen, cx, cy+11*s, cx-3.5*s, cy+6*s, cx+3.5*s, cy+6*s, allodsSapphHi)
			drawTriangle(screen, cx-11*s, cy, cx-6*s, cy-3.5*s, cx-6*s, cy+3.5*s, allodsSapphHi)
			drawTriangle(screen, cx+11*s, cy, cx+6*s, cy-3.5*s, cx+6*s, cy+3.5*s, allodsSapphHi)
		}

	case "auto":
		// Скрещённые мечи — индикатор автоатаки видимых врагов
		blade := allodsGoldDim
		if sim.AutoAttackVisible() {
			blade = allodsRubyHi
		}
		vector.StrokeLine(screen, cx-8*s, cy+8*s, cx+8*s, cy-8*s, 2.6*s, blade, true)
		vector.StrokeLine(screen, cx+8*s, cy+8*s, cx-8*s, cy-8*s, 2.6*s, blade, true)
		vector.StrokeLine(screen, cx-6*s, cy+2*s, cx-2*s, cy+6*s, 2.0*s, ink, true)
		vector.StrokeLine(screen, cx+6*s, cy+2*s, cx+2*s, cy+6*s, 2.0*s, ink, true)

	case "all":
		for _, dx := range []float32{-8, 0, 8} {
			dy := float32(2)
			if dx == 0 {
				dy = -1
			}
			vector.DrawFilledCircle(screen, cx+dx*s, cy+(-5+dy)*s, 3.0*s, ink, true)
			vector.DrawFilledRect(screen, cx+(dx-3)*s, cy+(-1+dy)*s, 6*s, 8*s, ink, false)
		}

	case "inv":
		vector.DrawFilledCircle(screen, cx, cy+3*s, 8.5*s, ink, true)
		vector.DrawFilledRect(screen, cx-4.5*s, cy-8*s, 9*s, 4*s, ink, false)
		vector.StrokeLine(screen, cx-6*s, cy-4*s, cx+6*s, cy-4*s, 2.2*s, allodsInnerDark, false)
		vector.DrawFilledCircle(screen, cx, cy+3*s, 3.0*s, allodsObsidian, true)

	case "magic":
		vector.DrawFilledCircle(screen, cx, cy, 9.5*s, allodsAmethyst, true)
		drawTriangle(screen, cx, cy-10*s, cx-4*s, cy+2*s, cx+4*s, cy+2*s, ink)
		drawTriangle(screen, cx, cy+10*s, cx-4*s, cy-2*s, cx+4*s, cy-2*s, ink)
		drawTriangle(screen, cx-10*s, cy, cx+2*s, cy-4*s, cx+2*s, cy+4*s, ink)
		drawTriangle(screen, cx+10*s, cy, cx-2*s, cy-4*s, cx-2*s, cy+4*s, ink)
		vector.DrawFilledCircle(screen, cx, cy, 2.5*s, allodsAmberHi, true)

	case "menu":
		for _, dy := range []float32{-6, 0, 6} {
			vector.StrokeLine(screen, cx-8*s, cy+dy*s, cx+8*s, cy+dy*s, 2.4*s, ink, false)
			vector.DrawFilledCircle(screen, cx-9*s, cy+dy*s, 1.5*s, allodsGoldHi, true)
			vector.DrawFilledCircle(screen, cx+9*s, cy+dy*s, 1.5*s, allodsGoldHi, true)
		}
	}
}

func drawRoundMedallion(screen *ebiten.Image, r image.Rectangle, fill, hi, lo color.RGBA, glowing bool) {
	cx := float32(r.Min.X+r.Max.X) * 0.5
	cy := float32(r.Min.Y+r.Max.Y) * 0.5
	rad := float32(r.Dx()) * 0.5
	s := rad / 28.0
	if s < 1 {
		s = 1
	}

	// Внешняя тень медальона
	vector.DrawFilledCircle(screen, cx+2*s, cy+2.5*s, rad+1.5*s, allodsShadow, true)
	// Мягкое янтарное свечение при включённой активной паузе
	if glowing {
		vector.StrokeCircle(screen, cx, cy, rad+2.5*s, 3.0*s, color.RGBA{R: 255, G: 210, B: 96, A: 140}, true)
	}
	// Внешний кованый бронзовый обод
	vector.DrawFilledCircle(screen, cx, cy, rad, allodsInnerDark, true)
	vector.StrokeCircle(screen, cx, cy, rad-1*s, 2.2*s, hi, true)
	// Внутренний углублённый диск
	vector.DrawFilledCircle(screen, cx, cy, rad-3.5*s, fill, true)
	vector.StrokeCircle(screen, cx, cy, rad-4.2*s, 1.2*s, lo, true)
	// 4 кованые золотые заклёпки по сторонам света
	rivetR := rad - 2.2*s
	for _, d := range [][2]float32{{0, -rivetR}, {0, rivetR}, {-rivetR, 0}, {rivetR, 0}} {
		vector.DrawFilledCircle(screen, cx+d[0], cy+d[1], 1.5*s, hi, true)
	}
}

// drawMobileTouchOverlay рисует аутентичную кованую бронзово-золотую панель в стиле «Аллодов II».
func drawMobileTouchOverlay(screen *ebiten.Image, paused, inMission bool) {
	if !isMobileOS() || screen == nil {
		return
	}
	b := screen.Bounds()
	mobileTouch.winW, mobileTouch.winH = b.Dx(), b.Dy()
	mobileTouch.isPaused = paused
	mobileTouch.inMission = inMission

	btns := mobileTouch.buttons()
	if len(btns) == 0 {
		return
	}

	// Общая резная каменная/бронзовая плашка-подложка только под верхней панелью (без круглых кнопок)
	var bar image.Rectangle
	hasBar := false
	for _, btn := range btns {
		if btn.round {
			continue
		}
		if !hasBar {
			bar = btn.rect
			hasBar = true
		} else {
			bar = bar.Union(btn.rect)
		}
	}
	if hasBar {
		frameRect := image.Rect(bar.Min.X-5, bar.Min.Y-5, bar.Max.X+5, bar.Max.Y+5)
		drawBevelPlate(screen, frameRect, allodsInnerDark, allodsBronze, allodsShadow)
	}

	for _, btn := range btns {
		fill, hi, lo := allodsObsidian, allodsGoldHi, allodsGoldDim
		if btn.id == "pause" && paused {
			fill, hi, lo = allodsAmberBg, allodsAmberHi, allodsBronze
		} else if btn.id == "auto" && sim.AutoAttackVisible() {
			fill, hi, lo = allodsRubyBg, allodsRubyHi, allodsBronze
		} else if btn.id == "mode" && mobileTouch.mode == touchModeGo {
			fill, hi, lo = allodsRubyBg, allodsRubyHi, allodsGoldDim
		} else if btn.id == "mode" && mobileTouch.mode == touchModeCam {
			fill, hi, lo = allodsSapphBg, allodsSapphHi, allodsGoldDim
		}
		if btn.round {
			glow := (btn.id == "pause" && paused) || (btn.id == "auto" && sim.AutoAttackVisible())
			drawRoundMedallion(screen, btn.rect, fill, hi, lo, glow)
		} else {
			drawBevelPlate(screen, btn.rect, fill, hi, lo)
		}
		drawGlyph(screen, btn.id, btn.rect, paused, mobileTouch.mode, mobileTouch.panelOpen)
	}

	// Визуальный отклик при активации выделения рамкой или зажатии заклинания на автокаст
	if inMission && mobileTouch.hasActive && (mobileTouch.singlePhase == singleSelect || mobileTouch.activeOnSpellbook) {
		r := float32(14 * mobileTouch.uiScale())
		vector.StrokeCircle(screen, float32(mobileTouch.startX), float32(mobileTouch.startY), r, 2.2, allodsAmberHi, true)
	}
}

// shopMobileInspectFirst на iOS/Android превращает первый тап по предмету в магазине
// в осмотр характеристик (курсор остаётся на предмете, подсказка открыта), а второй тап
// по тому же предмету — в перенос/покупку/снятие. Кнопки и стрелки срабатывают сразу.
func (a *App) shopMobileInspectFirst(view ShopScreenView, c ShopControl) bool {
	if !isMobileOS() {
		return false
	}
	return a.shopMobileInspectFirstCore(view, c)
}

func (a *App) shopMobileInspectFirstCore(view ShopScreenView, c ShopControl) bool {
	switch c.Kind {
	// Осмотр по первому тапу только для полок магазина и стола сделок,
	// чтобы не мешать мгновенному надеванию/снятию вещей на кукле (Doll) и в рюкзаке (Pack) в таверне и сети!
	case ShopControlShelfCell, ShopControlTableCell:
		key := ShopControl{Kind: c.Kind, Index: c.Index}
		base := shopDragGridBase(view, c)
		if a.shopMobileInspectedValid && a.shopMobileInspected == key && a.shopMobileInspectedBase == base {
			a.shopMobileInspectedValid = false
			return false
		}
		a.shopMobileInspected = key
		a.shopMobileInspectedBase = base
		a.shopMobileInspectedValid = true
		return true
	default:
		a.shopMobileInspectedValid = false
		return false
	}
}
