package game

import (
	"image"
	"image/color"
	"testing"
)

func TestRecolorMageBaseSilverHairAndHDDetail(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 160, 240))
	// Коричневые волосы в верхней части головы (x=80, y=18)
	img.SetRGBA(80, 18, color.RGBA{R: 92, G: 58, B: 32, A: 255})
	// Тёплая кожа в центре овала лица (x=80, y=48)
	skin := color.RGBA{R: 210, G: 162, B: 132, A: 255}
	img.SetRGBA(80, 48, skin)

	recolorMageBaseSilverHair(img)

	hair := img.RGBAAt(80, 18)
	if hair.R < 150 || hair.G < 150 || hair.B < 155 || hair.B <= hair.R {
		t.Fatalf("expected silver-grey hair, got %+v", hair)
	}
	gotSkin := img.RGBAAt(80, 48)
	if gotSkin != skin {
		t.Fatalf("face skin should remain unchanged: got %+v, want %+v", gotSkin, skin)
	}

	enhanceCharacterFigureHD(img)
	if img.RGBAAt(0, 0).A != 0 {
		t.Fatalf("transparent pixel should remain transparent")
	}
}
