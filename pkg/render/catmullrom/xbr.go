package catmullrom

// SmoothXBRShader — крае-ориентированный (edge-directed) GPU-шейдер для iOS/Android:
// объединяет мягкую бикубическую свёртку Mitchell-Netravali (B=1/3, C=1/3, без
// «звона» на траве и камнях) с диагональным сглаживанием контуров в стиле xBR.
// На плоских текстурах сохраняет естественную мягкость, а на диагональных ребрах
// (крыши, деревья, мечи, доспехи, портреты) устраняет пиксельные «лесенки».
const SmoothXBRShader = `//kage:unit pixels

package main

var Placement vec4
var Kernel vec2

func near(x float) float {
	b, c := Kernel.x, Kernel.y
	return ((12-9*b-6*c)*x*x*x + (-18+12*b+6*c)*x*x + (6 - 2*b)) / 6
}

func far(x float) float {
	b, c := Kernel.x, Kernel.y
	return ((-b-6*c)*x*x*x + (6*b+30*c)*x*x + (-12*b-48*c)*x + (8*b + 24*c)) / 6
}

func weights(f float) vec4 {
	return vec4(far(1+f), near(f), near(1-f), far(2-f))
}

func row(y float, x vec4, w vec4) vec4 {
	return w.x*imageSrc0UnsafeAt(vec2(x.x, y)) + w.y*imageSrc0UnsafeAt(vec2(x.y, y)) +
		w.z*imageSrc0UnsafeAt(vec2(x.z, y)) + w.w*imageSrc0UnsafeAt(vec2(x.w, y))
}

func luma(c vec4) float {
	return dot(c.rgb, vec3(0.299, 0.587, 0.114))
}

func Fragment(dstPos vec4, srcPos vec2, color vec4) vec4 {
	origin := imageSrc0Origin()
	lo := origin + 0.5
	hi := origin + imageSrc0Size() - 0.5
	t := (dstPos.xy-imageDstOrigin()-Placement.zw)/Placement.xy - 0.5
	i := floor(t)
	f := t - i
	c := origin + i + 0.5

	xs := clamp(vec4(c.x-1, c.x, c.x+1, c.x+2), vec4(lo.x), vec4(hi.x))
	ys := clamp(vec4(c.y-1, c.y, c.y+1, c.y+2), vec4(lo.y), vec4(hi.y))

	// 1. Базовая мягкая свёртка Mitchell-Netravali (4x4)
	wx := weights(f.x)
	wy := weights(f.y)
	cubic := wy.x*row(ys.x, xs, wx) + wy.y*row(ys.y, xs, wx) + wy.z*row(ys.z, xs, wx) + wy.w*row(ys.w, xs, wx)

	// 2. Диагональное сглаживание контуров (xBR-style edge-directed blend)
	// Четыре ближайших текселя вокруг субпиксельной точки f=(fx, fy):
	tl := imageSrc0UnsafeAt(vec2(xs.y, ys.y))
	tr := imageSrc0UnsafeAt(vec2(xs.z, ys.y))
	bl := imageSrc0UnsafeAt(vec2(xs.y, ys.z))
	br := imageSrc0UnsafeAt(vec2(xs.z, ys.z))

	dMain := abs(luma(tl) - luma(br)) // разница вдоль главной диагонали (\)
	dAnti := abs(luma(tr) - luma(bl)) // разница вдоль побочной диагонали (/)

	// Проекции вдоль каждой диагонали для плавного ребра без «ступенек»
	// Вдоль '\': верхний-правый и нижний-левый отделены диагональю (f.x - f.y)
	// Вдоль '/': верхний-левый и нижний-правый отделены диагональю (f.x + f.y - 1)
	diagDiff := abs(dMain - dAnti)
	edgeWeight := clamp((diagDiff - 0.06) * 2.2, 0.0, 0.58)

	var edgeCol vec4
	if dMain < dAnti {
		// Ребро идёт вдоль '\' (tl ≈ br)
		diagVal := mix(tl, br, 0.5*(f.x+f.y))
		side := f.x - f.y
		if side > 0 {
			edgeCol = mix(diagVal, tr, smoothstep(0.0, 0.85, side))
		} else {
			edgeCol = mix(diagVal, bl, smoothstep(0.0, 0.85, -side))
		}
	} else {
		// Ребро идёт вдоль '/' (tr ≈ bl)
		diagVal := mix(bl, tr, 0.5*(f.x+(1.0-f.y)))
		side := f.x + f.y - 1.0
		if side > 0 {
			edgeCol = mix(diagVal, br, smoothstep(0.0, 0.85, side))
		} else {
			edgeCol = mix(diagVal, tl, smoothstep(0.0, 0.85, -side))
		}
	}

	acc := mix(cubic, edgeCol, edgeWeight)
	acc = clamp(acc*color, vec4(0), vec4(1))
	return vec4(min(acc.rgb, vec3(acc.a)), acc.a)
}
`
