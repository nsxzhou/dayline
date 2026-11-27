package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// trayIcon 画一枚 32px（@2x 16pt）模板图标：菜单栏会按系统外观自动着色。
//
// 形状与「日晷光隙」主图标统一：圆角外框内一道极细纵向脊线，上方三分之一处落一枚「此刻」圆点。
func trayIcon() []byte {
	const n = 32
	img := image.NewRGBA(image.Rect(0, 0, n, n))

	const (
		cx     = 16.0
		cy     = 16.0
		half   = 11.5
		corner = 4.2
		stroke = 1.9
		dotY   = 12.2
		dotR   = 2.65
	)

	for py := 0; py < n; py++ {
		for px := 0; px < n; px++ {
			var aSum float64
			for sy := 0; sy < 2; sy++ {
				for sx := 0; sx < 2; sx++ {
					x := float64(px) + (float64(sx)+0.5)*0.5
					y := float64(py) + (float64(sy)+0.5)*0.5

					// 1. 圆角外框描边。
					dBox := trayRoundRect(x-cx, y-cy, half, half, corner)
					aFrame := traySmooth(0.6, -0.6, math.Abs(dBox)-stroke*0.5)

					// 2. 中央纵向细线（在圆点周围留 1.3px 呼吸间隙）。
					dLine := trayCapsule(x, y, cx, 7.6, cx, 24.4, 0.95)
					dDot := math.Hypot(x-cx, y-dotY) - dotR
					aLine := traySmooth(0.6, -0.6, dLine) * traySmooth(0.7, 1.8, dDot)

					// 3. 上三分之一处「此刻」实心圆点。
					aDot := traySmooth(0.6, -0.6, dDot)

					a := math.Max(aFrame, math.Max(aLine, aDot))
					aSum += a
				}
			}
			aAvg := aSum * 0.25
			if aAvg <= 0.01 {
				continue
			}
			alpha := uint8(math.Round(aAvg * 255))
			img.SetRGBA(px, py, color.RGBA{R: 0, G: 0, B: 0, A: alpha})
		}
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

func trayRoundRect(x, y, bx, by, r float64) float64 {
	qx := math.Abs(x) - (bx - r)
	qy := math.Abs(y) - (by - r)
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - r
}

func trayCapsule(px, py, ax, ay, bx, by, r float64) float64 {
	pax, pay := px-ax, py-ay
	bax, bay := bx-ax, by-ay
	t := (pax*bax + pay*bay) / (bax*bax + bay*bay)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return math.Hypot(pax-bax*t, pay-bay*t) - r
}

func traySmooth(e0, e1, x float64) float64 {
	t := (x - e0) / (e1 - e0)
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}
	return t * t * (3 - 2*t)
}
