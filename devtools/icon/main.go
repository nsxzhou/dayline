// Command icon 生成 resources/icon.png：日晷光隙（哑光深石板、纵向光槽与钴蓝玻璃珠）。
//
//	go run ./devtools/icon
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"runtime"
	"sync"
)

const size = 1024

type rgb struct{ r, g, b float64 }

func (c rgb) add(o rgb) rgb     { return rgb{c.r + o.r, c.g + o.g, c.b + o.b} }
func (c rgb) mul(s float64) rgb { return rgb{c.r * s, c.g * s, c.b * s} }
func mixRGB(a, b rgb, t float64) rgb {
	t = clamp01(t)
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func main() {
	dst := image.NewRGBA(image.Rect(0, 0, size, size))

	workers := runtime.NumCPU()
	if workers < 1 {
		workers = 1
	}
	var wg sync.WaitGroup
	rowsPerWorker := (size + workers - 1) / workers
	for w := 0; w < workers; w++ {
		y0 := w * rowsPerWorker
		y1 := y0 + rowsPerWorker
		if y1 > size {
			y1 = size
		}
		if y0 >= y1 {
			continue
		}
		wg.Add(1)
		go func(startY, endY int) {
			defer wg.Done()
			for py := startY; py < endY; py++ {
				for px := 0; px < size; px++ {
					var rSum, gSum, bSum, aSum float64
					for sy := 0; sy < 2; sy++ {
						for sx := 0; sx < 2; sx++ {
							x := float64(px) + (float64(sx)+0.5)*0.5
							y := float64(py) + (float64(sy)+0.5)*0.5
							c, a := sample(x, y)
							rSum += c.r * a
							gSum += c.g * a
							bSum += c.b * a
							aSum += a
						}
					}
					aAvg := aSum * 0.25
					if aAvg <= 0 {
						continue
					}
					dst.SetRGBA(px, py, color.RGBA{
						R: uint8(math.Round(clamp01(rSum*0.25) * 255)),
						G: uint8(math.Round(clamp01(gSum*0.25) * 255)),
						B: uint8(math.Round(clamp01(bSum*0.25) * 255)),
						A: uint8(math.Round(clamp01(aAvg) * 255)),
					})
				}
			}
		}(y0, y1)
	}
	wg.Wait()

	f, err := os.Create("resources/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, dst); err != nil {
		log.Fatal(err)
	}
}

func sample(x, y float64) (rgb, float64) {
	const (
		cx     = 512.0
		cy     = 512.0
		half   = 510.0
		corner = 232.0 // macOS 图标标准圆角比例（1024 下约 22.5%）
		slotY0 = 186.0
		slotY1 = 838.0
		slotR  = 25.0
		beadX  = 512.0
		beadY  = 348.0
		beadR  = 36.5
	)

	// 1. macOS 连续圆角外轮廓（圆角矩形与超椭圆融合，直边利落、转角柔和）。
	dOuter := sdMacIcon(x-cx, y-cy, half, corner)
	if dOuter > 1.5 {
		return rgb{}, 0
	}
	alpha := smoothstep(1.2, -0.8, dOuter)

	// 2. 哑光深石板底色 + 建筑斜射日晷光影。
	nx := (x - cx) / half
	ny := (y - cy) / half

	base := mixRGB(rgb{0.158, 0.162, 0.172}, rgb{0.082, 0.085, 0.093}, clamp01(0.46+0.36*ny+0.18*nx))

	// 建筑斜射光影（约 36 度斜向光带与天鹅绒阴影，增强日晷空间感）。
	diag := 0.80*nx + 0.60*ny
	sunBand := math.Exp(-math.Pow((diag-0.16)/0.50, 2))
	shadowBand := math.Exp(-math.Pow((diag+0.34)/0.44, 2))
	base = base.add(rgb{0.068, 0.070, 0.076}.mul(sunBand))
	base = mixRGB(base, rgb{0.058, 0.060, 0.068}, shadowBand*0.42)

	// 细微哑光石板肌理（多尺度矿石细粒 + 极淡天然纹理）。
	coarse := fbm(x*0.026, y*0.026) - 0.5
	fine := valueNoise(x*0.24, y*0.24) - 0.5
	grain := coarse*0.028 + fine*0.020
	base = base.add(rgb{grain, grain, grain * 1.03})

	// 3. 外缘精密倒角（顶部与左上微高光，底部与右下沉稳暗棱）。
	edgeDist := -dOuter
	if edgeDist < 24.0 {
		tEdge := 1.0 - edgeDist/24.0
		gx, gy := macIconNormal(x-cx, y-cy, half, corner)
		dotL := gx*(-0.48) + gy*(-0.88)
		bevelProfile := smoothstep(0.0, 0.78, tEdge)
		if dotL > 0 {
			base = base.add(rgb{0.155, 0.160, 0.172}.mul(dotL * bevelProfile))
		} else {
			base = mixRGB(base, rgb{0.025, 0.027, 0.032}, (-dotL)*bevelProfile*0.68)
		}
		rim := math.Exp(-math.Pow((edgeDist-2.0)/1.6, 2))
		rimLight := clamp01(0.28 + 0.72*math.Max(0, dotL))
		base = base.add(rgb{0.09, 0.095, 0.105}.mul(rim * rimLight))
	}

	// 4. 中央凹陷光槽（日晷光隙）。
	dSlot := sdCapsule(x, y, cx, slotY0, cx, slotY1, slotR)

	if dSlot > 0 && dSlot < 20.0 {
		tLip := 1.0 - dSlot/20.0
		lipSide := clamp01((x - cx) / (slotR + 10.0))
		rimSharp := math.Exp(-math.Pow((dSlot-2.2)/2.1, 2))
		if x > cx {
			base = base.add(rgb{0.105, 0.110, 0.125}.mul(rimSharp * lipSide))
		} else {
			base = mixRGB(base, rgb{0.035, 0.037, 0.042}, rimSharp*0.48*tLip)
		}
	}

	if dSlot <= 1.2 {
		inMask := smoothstep(1.2, -1.0, dSlot)
		depth := clamp01(-dSlot / slotR)

		wallGrad := clamp01((x - (cx - slotR)) / (2.0 * slotR))
		cavity := mixRGB(rgb{0.026, 0.028, 0.034}, rgb{0.088, 0.092, 0.106}, math.Pow(wallGrad, 1.55))
		cavity = mixRGB(cavity, rgb{0.020, 0.022, 0.028}, depth*0.32)

		vFade := smoothstep(slotY0-slotR+4, slotY0+30, y) * smoothstep(slotY1+slotR-4, slotY1-30, y)
		dxSlot := math.Abs(x - cx)
		beamCore := math.Exp(-math.Pow(dxSlot/3.8, 2)) * vFade
		beamHalo := math.Exp(-math.Pow(dxSlot/13.5, 2)) * vFade
		vBoost := 0.84 + 0.16*math.Exp(-math.Pow((y-460.0)/260.0, 2))

		cavity = cavity.add(rgb{0.17, 0.19, 0.23}.mul(beamHalo * 0.55 * vBoost))
		cavity = mixRGB(cavity, rgb{0.92, 0.94, 0.98}, clamp01(beamCore*0.94*vBoost))

		base = mixRGB(base, cavity, inMask)
	}

	// 5. 钴蓝玻璃珠投射在石板与光槽上的阴影与蓝色焦散光。
	dxSh := (x - (beadX + 19.0)) / 42.0
	dySh := (y - (beadY + 21.0)) / 42.0
	shDist2 := dxSh*dxSh + dySh*dySh
	if shDist2 < 2.6 {
		sh := math.Exp(-shDist2 * 2.2)
		base = mixRGB(base, rgb{0.015, 0.020, 0.038}, sh*0.68)
	}
	dxCa := (x - (beadX + 16.0)) / 27.0
	dyCa := (y - (beadY + 17.0)) / 27.0
	caDist2 := dxCa*dxCa + dyCa*dyCa
	if caDist2 < 3.0 {
		ca := math.Exp(-caDist2 * 2.3)
		base = base.add(rgb{0.03, 0.25, 0.68}.mul(ca * 0.52))
	}

	// 6. 半透明钴蓝玻璃珠（「此刻」节点）。
	dBead := math.Hypot(x-beadX, y-beadY) - beadR
	if dBead <= 1.2 {
		beadMask := smoothstep(1.2, -0.8, dBead)
		sx := (x - beadX) / beadR
		sy := (y - beadY) / beadR
		r2 := sx*sx + sy*sy
		sz := math.Sqrt(math.Max(0, 1.0-r2))

		// 折射透出背后银白光线（更通透的玻璃材质感）。
		refractX := cx + (x-cx)*0.62
		beamBehind := math.Exp(-math.Pow(math.Abs(refractX-cx)/5.5, 2))

		// 深邃透蓝核心 + 菲涅尔冰蓝玻璃边缘。
		fresnel := math.Pow(1.0-sz, 2.0)
		beadCol := mixRGB(rgb{0.025, 0.14, 0.42}, rgb{0.04, 0.34, 0.84}, sz*0.60)
		beadCol = beadCol.add(rgb{0.12, 0.32, 0.62}.mul(beamBehind * sz * 0.65))

		// 右下方内部玻璃焦散月牙。
		cax := sx - 0.28
		cay := sy - 0.32
		innerCaustic := math.Exp(-(cax*cax+cay*cay)/0.20) * smoothstep(0.06, 0.68, sz)
		beadCol = beadCol.add(rgb{0.18, 0.58, 1.00}.mul(innerCaustic * 0.82))

		// 冰蓝菲涅尔高光环。
		rimDir := clamp01(0.42 + 0.58*(-sx*0.5-sy*0.7))
		beadCol = beadCol.add(rgb{0.34, 0.72, 1.00}.mul(fresnel * (0.38 + 0.48*rimDir)))

		// 左上方锐利玻璃高光点。
		h1x := sx + 0.34
		h1y := sy + 0.38
		specSharp := math.Exp(-(h1x*h1x+h1y*h1y)/0.018)
		specSoft := math.Exp(-(h1x*h1x+h1y*h1y)/0.11)
		beadCol = beadCol.add(rgb{0.88, 0.95, 1.00}.mul(specSharp * 0.96))
		beadCol = beadCol.add(rgb{0.38, 0.70, 1.00}.mul(specSoft * 0.28))

		// 右下角极细反光点。
		h2x := sx - 0.44
		h2y := sy - 0.46
		specBounce := math.Exp(-(h2x*h2x+h2y*h2y)/0.036)
		beadCol = beadCol.add(rgb{0.48, 0.80, 1.00}.mul(specBounce * 0.38))

		edgeAO := smoothstep(0.24, 0.0, sz)
		beadCol = mixRGB(beadCol, rgb{0.015, 0.08, 0.24}, edgeAO*0.38)

		base = mixRGB(base, beadCol, beadMask)
	}

	return base, alpha
}

// sdMacIcon 混合标准圆角矩形与连续曲率超椭圆，贴合 macOS 图标视觉轮廓。
func sdMacIcon(x, y, half, corner float64) float64 {
	dRound := sdRoundRect(x, y, half, half, corner)
	ax := math.Abs(x) / half
	ay := math.Abs(y) / half
	const n = 5.4
	dSq := (math.Pow(math.Pow(ax, n)+math.Pow(ay, n), 1.0/n) - 1.0) * half
	return dRound*0.65 + dSq*0.35
}

func sdRoundRect(x, y, bx, by, r float64) float64 {
	qx := math.Abs(x) - (bx - r)
	qy := math.Abs(y) - (by - r)
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - r
}

func macIconNormal(x, y, half, corner float64) (float64, float64) {
	const eps = 1.0
	dx := sdMacIcon(x+eps, y, half, corner) - sdMacIcon(x-eps, y, half, corner)
	dy := sdMacIcon(x, y+eps, half, corner) - sdMacIcon(x, y-eps, half, corner)
	l := math.Hypot(dx, dy)
	if l == 0 {
		return 0, 0
	}
	return dx / l, dy / l
}

func sdCapsule(px, py, ax, ay, bx, by, r float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	h := clamp01((pax*bax + pay*bay) / (bax*bax + bay*bay))
	return math.Hypot(pax-bax*h, pay-bay*h) - r
}

func fbm(x, y float64) float64 {
	v := 0.0
	amp := 0.5
	freq := 1.0
	for range 3 {
		v += amp * valueNoise(x*freq, y*freq)
		freq *= 2.07
		amp *= 0.5
	}
	return v / 0.875
}

func valueNoise(x, y float64) float64 {
	xi := math.Floor(x)
	yi := math.Floor(y)
	xf := x - xi
	yf := y - yi
	u := xf * xf * (3 - 2*xf)
	v := yf * yf * (3 - 2*yf)

	a := hash2(int(xi), int(yi))
	b := hash2(int(xi)+1, int(yi))
	c := hash2(int(xi), int(yi)+1)
	d := hash2(int(xi)+1, int(yi)+1)

	return (a*(1-u)+b*u)*(1-v) + (c*(1-u)+d*u)*v
}

func hash2(x, y int) float64 {
	h := uint64(x)*374761393 + uint64(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xFFFF) / 65535.0
}

func smoothstep(e0, e1, x float64) float64 {
	t := clamp01((x - e0) / (e1 - e0))
	return t * t * (3 - 2*t)
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
