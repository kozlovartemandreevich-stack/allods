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

	// На миссии должны быть 7 кнопок в левом верхнем углу (не пересекаться с правым HUD)
	btns := mobileTouch.buttons()
	if len(btns) != 7 {
		t.Fatalf("expected 7 mission buttons, got %d", len(btns))
	}
	for _, b := range btns {
		if b.rect.Max.X >= mobileTouch.winW-180 {
			t.Fatalf("button %s overlaps right HUD: %v", b.id, b.rect)
		}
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
