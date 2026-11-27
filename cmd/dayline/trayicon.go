package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// trayIcon 画一枚 32px 的书签模板图标：菜单栏会按系统外观着色。
//
// 形状与右缘书签一致：上方矩形，底部剪出 V 形缺口。
func trayIcon() []byte {
	const n = 32
	img := image.NewRGBA(image.Rect(0, 0, n, n))
	ink := color.RGBA{R: 0, G: 0, B: 0, A: 255}
	for y := 5; y < 28; y++ {
		for x := 10; x < 22; x++ {
			// 底部的 V 形缺口：从 18 往下逐渐变宽，留出两个尖角。
			if y >= 18 {
				half := (y - 18) / 2
				if x >= 16-half && x < 16+half {
					continue
				}
			}
			img.SetRGBA(x, y, ink)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}
