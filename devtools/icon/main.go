// Command icon 生成 resources/icon.png：暖纸底、朱红脊线与印章。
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

	xdraw "golang.org/x/image/draw"
)

const (
	size   = 1024
	scale  = 3
	canvas = size * scale
)

var (
	paper  = color.RGBA{0xFA, 0xF7, 0xF1, 0xFF}
	border = color.RGBA{0xE4, 0xDC, 0xCD, 0xFF}
	seal   = color.RGBA{0xB8, 0x40, 0x2A, 0xFF}
	bone   = color.RGBA{0xFF, 0xF9, 0xF2, 0xFF}
	muted  = color.RGBA{0xD0, 0xC5, 0xB1, 0xFF}
)

func main() {
	big := image.NewRGBA(image.Rect(0, 0, canvas, canvas))
	for py := 0; py < canvas; py++ {
		for px := 0; px < canvas; px++ {
			x := float64(px) / scale
			y := float64(py) / scale
			if !roundRect(x, y, 0, 0, size, size, 224) {
				continue
			}
			c := paper
			// 1px 边线：贴着圆角内缘。
			if !roundRect(x, y, 1.5, 1.5, size-3, size-3, 222) {
				c = border
			}
			// 脊线。
			if x >= 498 && x < 526 && y >= 232 && y < 820 {
				c = seal
			}
			// 现在的刻度：从脊线向右一小段。
			if y >= 622 && y < 632 && x >= 526 && x < 592 {
				c = muted
			}
			// 印章：压在脊线上，内留一圈骨白细框。
			if roundRect(x, y, 412, 220, 200, 200, 16) {
				c = seal
				if roundRect(x, y, 424, 232, 176, 176, 12) &&
					!roundRect(x, y, 426, 234, 172, 172, 12) {
					c = bone
				}
			}
			// 现在的小红点。
			if dist(x, y, 512, 627) <= 15 {
				c = seal
			}
			big.SetRGBA(px, py, c)
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), big, big.Bounds(), xdraw.Over, nil)
	f, err := os.Create("resources/icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, dst); err != nil {
		log.Fatal(err)
	}
}

func roundRect(x, y, rx, ry, w, h, r float64) bool {
	cx := math.Min(math.Max(x, rx+r), rx+w-r)
	cy := math.Min(math.Max(y, ry+r), ry+h-r)
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

func dist(x, y, cx, cy float64) float64 {
	dx, dy := x-cx, y-cy
	return math.Sqrt(dx*dx + dy*dy)
}
