package ui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	"againrom/pkg/render/catmullrom"
)

func TestSmoothXBRShaderCompiles(t *testing.T) {
	sh, err := ebiten.NewShader([]byte(catmullrom.SmoothXBRShader))
	if err != nil {
		t.Fatalf("SmoothXBRShader failed to compile: %v", err)
	}
	if sh == nil {
		t.Fatalf("SmoothXBRShader returned nil shader")
	}
}

func TestMobileResetAndButtonLayout(t *testing.T) {
	mobileTouch = mobileTouchState{
		winW:        1024,
		winH:        768,
		inMission:   true,
		panelOpen:   true,
		hasActive:   true,
		twoFinger:   true,
		twoDragging: true,
		longFired:   true,
	}
	ResetMobileTouch()
	if mobileTouch.hasActive || mobileTouch.twoFinger || mobileTouch.twoDragging || mobileTouch.longFired {
		t.Fatalf("ResetMobileTouch did not clear gesture state: %+v", mobileTouch)
	}

	// На миссии должны быть 8 кнопок: 2 круглых медальона слева снизу (пауза + автоатака) + 6 кнопок верхней панели
	btns := mobileTouch.buttons()
	if len(btns) != 8 {
		t.Fatalf("expected 8 mission buttons, got %d", len(btns))
	}
	var pauseBtn, autoBtn *touchButton
	for i := range btns {
		b := btns[i]
		if b.rect.Max.X >= mobileTouch.winW-180 {
			t.Fatalf("button %s overlaps right HUD: %v", b.id, b.rect)
		}
		if b.id == "pause" {
			pauseBtn = &btns[i]
		}
		if b.id == "auto" {
			autoBtn = &btns[i]
		}
	}
	if pauseBtn == nil || !pauseBtn.round {
		t.Fatalf("expected round pause button, got %+v", pauseBtn)
	}
	if autoBtn == nil || !autoBtn.round {
		t.Fatalf("expected round auto-attack button, got %+v", autoBtn)
	}
	if pauseBtn.rect.Min.Y < mobileTouch.winH/2 || pauseBtn.rect.Max.X > mobileTouch.winW/3 {
		t.Fatalf("pause button should be in bottom-left corner, got %v", pauseBtn.rect)
	}
	// Кнопки должны находиться выше нижней полосы инвентаря (~19% высоты экрана)
	invTop := mobileTouch.winH - mobileTouch.winH*19/100
	if pauseBtn.rect.Max.Y > invTop {
		t.Fatalf("pause button overlaps bottom inventory bar: maxY=%d > invTop=%d", pauseBtn.rect.Max.Y, invTop)
	}
	if autoBtn.rect.Min.Y != pauseBtn.rect.Min.Y || autoBtn.rect.Min.X <= pauseBtn.rect.Max.X {
		t.Fatalf("auto button should sit right next to pause button, pause=%v auto=%v", pauseBtn.rect, autoBtn.rect)
	}
	// Круглые пауза и автоатака остаются видимыми даже при свёрнутой верхней панели
	mobileTouch.panelOpen = false
	collapsed := mobileTouch.buttons()
	if len(collapsed) != 3 || collapsed[0].id != "pause" || collapsed[1].id != "auto" || !collapsed[1].round {
		t.Fatalf("expected round pause + auto + toggle when collapsed, got %+v", collapsed)
	}
	// Проверка кругового hitButton по центру паузы
	cx := (pauseBtn.rect.Min.X + pauseBtn.rect.Max.X) / 2
	cy := (pauseBtn.rect.Min.Y + pauseBtn.rect.Max.Y) / 2
	if id, ok := mobileTouch.hitButton(cx, cy); !ok || id != "pause" {
		t.Fatalf("hitButton at pause center (%d,%d) = (%q,%v), want pause", cx, cy, id, ok)
	}

	// Вне миссии (главное меню / город) остаётся только 1 кнопка «Меню»
	mobileTouch.inMission = false
	menuBtns := mobileTouch.buttons()
	if len(menuBtns) != 1 || menuBtns[0].id != "menu" {
		t.Fatalf("expected only menu button outside mission, got %+v", menuBtns)
	}
}

func TestMobileSetCursorClampsOutOfZeroEdge(t *testing.T) {
	m := &mobileTouchState{winW: 1024, winH: 768}
	var in appInput
	m.setCursor(&in, 0, 0)
	if in.CursorX != 1 || in.CursorY != 1 || in.Viewer.CursorX != 1 || in.Viewer.CursorY != 1 {
		t.Fatalf("cursor not clamped away from (0,0): %+v", image.Pt(in.CursorX, in.CursorY))
	}
	m.setCursor(&in, 5000, 5000)
	if in.CursorX != 1022 || in.CursorY != 766 {
		t.Fatalf("cursor not clamped inside window: %d,%d", in.CursorX, in.CursorY)
	}
}

func TestShopMobileInspectFirstTapThenBuy(t *testing.T) {
	a := &App{}
	view := ShopScreenView{}
	item0 := ShopControl{Kind: ShopControlShelfCell, Index: 0}
	item1 := ShopControl{Kind: ShopControlShelfCell, Index: 1}
	btn := ShopControl{Kind: ShopControlButton, Index: 0}

	// Первый тап по предмету 0 — только осмотр (не покупать)
	if !a.shopMobileInspectFirstCore(view, item0) {
		t.Fatalf("first tap on shelf item should inspect, not buy")
	}
	// Тап по другому предмету 1 — снова осмотр нового предмета
	if !a.shopMobileInspectFirstCore(view, item1) {
		t.Fatalf("first tap on another shelf item should inspect, not buy")
	}
	// Повторный тап по предмету 1 — покупка/перенос
	if a.shopMobileInspectFirstCore(view, item1) {
		t.Fatalf("second tap on same shelf item should buy/move")
	}
	// Обычные кнопки магазина, кукла героя (снятие) и рюкзак (надевание) срабатывают с первого тапа
	if a.shopMobileInspectFirstCore(view, btn) {
		t.Fatalf("shop button should trigger on first tap")
	}
	if a.shopMobileInspectFirstCore(view, ShopControl{Kind: ShopControlDoll, Index: 1}) {
		t.Fatalf("doll unequip should trigger on first tap")
	}
	if a.shopMobileInspectFirstCore(view, ShopControl{Kind: ShopControlPackCell, Index: 0}) {
		t.Fatalf("pack equip/click should trigger on first tap")
	}
}
