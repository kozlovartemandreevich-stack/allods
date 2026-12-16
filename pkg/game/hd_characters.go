package game

import (
	"image"
	"sync/atomic"
)

var hdCharacters atomic.Bool

// SetHDCharacters включает улучшенную HD-детализацию фигурок/портретов персонажей
// и серебристо-седые волосы у магов (включается на iOS/Android, на ПК выключено).
func SetHDCharacters(on bool) { hdCharacters.Store(on) }

// HDCharacters возвращает, включена ли HD-детализация персонажей.
func HDCharacters() bool { return hdCharacters.Load() }

// recolorMageBaseSilverHair перекрашивает волосы мага на базовой фигурке (160x240)
// в благородный серебристо-седой оттенок, сохраняя естественный тон лица и кожи.
func recolorMageBaseSilverHair(img *image.RGBA) {
	if img == nil {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 80 || h < 100 {
		return
	}
	// Область головы и волос на фигурке 160x240 (верхняя часть, до плеч)
	x0 := b.Min.X + w*28/100
	x1 := b.Min.X + w*72/100
	y0 := b.Min.Y
	y1 := b.Min.Y + h*36/100

	// Внутренний овал лица (глаза, нос, губы, щёки) — защищаем от перекраски
	faceCX := float64(b.Min.X) + float64(w)*0.50
	faceCY := float64(b.Min.Y) + float64(h)*0.205
	faceRX := float64(w) * 0.085
	faceRY := float64(h) * 0.068

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			o := img.PixOffset(x, y)
			a := img.Pix[o+3]
			if a < 128 {
				continue
			}
			r, g, bl := int(img.Pix[o]), int(img.Pix[o+1]), int(img.Pix[o+2])

			// Не трогаем кожу внутри овала лица
			dx := (float64(x) - faceCX) / faceRX
			dy := (float64(y) - faceCY) / faceRY
			inFace := dx*dx+dy*dy <= 1.0

			// Определяем тёплый телесный тон кожи (R > G > B с характерной разницей)
			isSkin := r >= 135 && g >= 85 && r > g+12 && g > bl+8 && (r-bl) >= 28 && (r-bl) <= 95
			if inFace && (isSkin || (r > 110 && g > 70 && r >= g)) {
				continue
			}
			// Исключаем яркую одежду/мантию (синий, зелёный, пурпурный)
			if bl > r+15 || g > r+12 {
				continue
			}
			// В области короны головы и прядей вокруг лица перекрашиваем тёмные,
			// каштановые, рыжие и русые волосы (но не чистую кожу ниже подбородка)
			if isSkin && y > b.Min.Y+h*22/100 {
				continue
			}

			luma := (299*r + 587*g + 114*bl) / 1000
			// Преобразуем яркость пряди в благородный серебристо-седой диапазон [135..242]
			silver := 135 + (luma*115)/255
			if silver > 242 {
				silver = 242
			}
			sr := clampByte(silver - 4)
			sg := clampByte(silver)
			sb := clampByte(silver + 9)
			img.Pix[o] = sr
			img.Pix[o+1] = sg
			img.Pix[o+2] = sb
		}
	}
}

// enhanceCharacterFigureHD добавляет аккуратную HD-детализацию (микроконтраст и чёткость
// контуров доспехов, складок мантии, лица и оружия) без ореолов на прозрачных краях.
func enhanceCharacterFigureHD(img *image.RGBA) {
	if img == nil {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 4 || h < 4 {
		return
	}
	src := make([]byte, len(img.Pix))
	copy(src, img.Pix)
	stride := img.Stride

	const amount = 34 // ~0.34 локальной резкости
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			o := y*stride + x*4
			if src[o+3] < 200 {
				continue
			}
			// Если рядом есть прозрачный пиксель — не перешарпливаем край, чтобы не было ореола
			if src[o-4+3] < 200 || src[o+4+3] < 200 || src[o-stride+3] < 200 || src[o+stride+3] < 200 {
				continue
			}
			for c := 0; c < 3; c++ {
				center := int(src[o+c])
				avg := (int(src[o-4+c]) + int(src[o+4+c]) + int(src[o-stride+c]) + int(src[o+stride+c])) / 4
				diff := center - avg
				v := center + (diff*amount)/100
				img.Pix[o+c] = clampByte(v)
			}
		}
	}
}

func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
