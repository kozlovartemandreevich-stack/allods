package ui

import "image"

// enhanceUnitSpriteHD улучшает детализацию фигурок персонажей на карте (iOS/Android):
// - для магов перекрашивает волосы в верхней части головы в серебристо-седой цвет;
// - для всех юнитов усиливает микроконтраст брони/одежды/оружия и глубину силуэта.
func enhanceUnitSpriteHD(img *image.RGBA, isUnit, isMage bool) {
	if img == nil || !isUnit {
		return
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 4 || h < 4 {
		return
	}

	if isMage {
		recolorUnitMageSilverHair(img)
	}

	src := make([]byte, len(img.Pix))
	copy(src, img.Pix)
	stride := img.Stride

	// 1. Локальная HD-детализация (микроконтраст внутри силуэта) + лёгкая глубина контура
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			o := y*stride + x*4
			if src[o+3] < 200 {
				continue
			}
			// Проверяем 4 соседей для определения края силуэта
			leftOpaque := x > 0 && src[o-4+3] >= 200
			rightOpaque := x < w-1 && src[o+4+3] >= 200
			upOpaque := y > 0 && src[o-stride+3] >= 200
			downOpaque := y < h-1 && src[o+stride+3] >= 200

			if leftOpaque && rightOpaque && upOpaque && downOpaque {
				// Внутренний пиксель: чёткая проработка деталей брони, щита, складок
				for c := 0; c < 3; c++ {
					center := int(src[o+c])
					avg := (int(src[o-4+c]) + int(src[o+4+c]) + int(src[o-stride+c]) + int(src[o+stride+c])) / 4
					v := center + ((center-avg)*40)/100
					img.Pix[o+c] = clampUnitByte(v)
				}
			} else {
				// Внешний край фигурки: мягкий верхне-левый блик и контрастный нижне-правый контур
				delta := 0
				if !upOpaque || !leftOpaque {
					delta = 10
				} else if !downOpaque || !rightOpaque {
					delta = -16
				}
				if delta != 0 {
					for c := 0; c < 3; c++ {
						img.Pix[o+c] = clampUnitByte(int(src[o+c]) + delta)
					}
				}
			}
		}
	}
}

// recolorUnitMageSilverHair перекрашивает волосы на малых боевых спрайтах мага на карте
// в серебристо-седой цвет (верхняя четверть непрозрачного силуэта, без затрагивания мантии и кожи).
func recolorUnitMageSilverHair(img *image.RGBA) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	minY, maxY := h, -1
	minX, maxX := w, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if img.Pix[y*img.Stride+x*4+3] >= 200 {
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxY <= minY+6 || maxX <= minX+4 {
		return
	}
	oh := maxY - minY + 1
	// Верхняя зона головы/волос: первые 26% высоты фигурки
	headBottom := minY + (oh*26)/100
	centerX := (minX + maxX) / 2
	halfHeadW := (maxX - minX) / 3
	if halfHeadW < 5 {
		halfHeadW = 5
	}

	for y := minY; y <= headBottom; y++ {
		for x := max(minX, centerX-halfHeadW); x <= min(maxX, centerX+halfHeadW); x++ {
			o := y*img.Stride + x*4
			if img.Pix[o+3] < 200 {
				continue
			}
			r, g, bl := int(img.Pix[o]), int(img.Pix[o+1]), int(img.Pix[o+2])
			// Исключаем яркую цветную одежду/эффекты (синие/красные/зелёные цвета)
			if bl > r+18 || g > r+15 || (r > 170 && g < 80 && bl < 80) {
				continue
			}
			// Исключаем светло-розовую кожу в нижней части головы
			isSkin := r >= 155 && g >= 100 && r > g+16 && g > bl+10
			if isSkin && y > minY+(oh*15)/100 {
				continue
			}
			luma := (299*r + 587*g + 114*bl) / 1000
			silver := 172 + (luma*74)/255
			if silver > 246 {
				silver = 246
			}
			img.Pix[o] = clampUnitByte(silver - 4)
			img.Pix[o+1] = clampUnitByte(silver)
			img.Pix[o+2] = clampUnitByte(silver + 8)
		}
	}
}

func clampUnitByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
