package main

import (
	"fmt"
	"image"
	"image/color"

	"golang.org/x/image/draw"
)

// ColorBlocksOptions 半色块字符画选项
type ColorBlocksOptions struct {
	OutputWidth    int
	Scale          float64
	AlphaThreshold int
	Colored        bool
}

func imageToColorBlocks(img image.Image, opts ColorBlocksOptions) []string {
	if opts.OutputWidth <= 0 {
		opts.OutputWidth = 50
	}
	if opts.Scale == 0 {
		opts.Scale = 1.0
	}
	if opts.AlphaThreshold == 0 {
		opts.AlphaThreshold = 128
	}

	bounds := img.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()

	// 1. 从原图分离 RGBA 通道（与 Python 一致）
	rChannel := image.NewGray(bounds)
	gChannel := image.NewGray(bounds)
	bChannel := image.NewGray(bounds)
	alphaMaskSrc := image.NewGray(bounds)

	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			r32, g32, b32, a32 := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			rChannel.SetGray(x, y, color.Gray{Y: uint8(r32 >> 8)})
			gChannel.SetGray(x, y, color.Gray{Y: uint8(g32 >> 8)})
			bChannel.SetGray(x, y, color.Gray{Y: uint8(b32 >> 8)})
			if int(a32>>8) > opts.AlphaThreshold {
				alphaMaskSrc.SetGray(x, y, color.Gray{Y: 255})
			} else {
				alphaMaskSrc.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	// 2. 计算目标像素尺寸
	pixelWidth := opts.OutputWidth
	pixelHeight := int(float64(pixelWidth) * float64(srcH) / float64(srcW) * opts.Scale)
	if pixelHeight%2 != 0 {
		pixelHeight++
	}
	if pixelHeight < 2 {
		pixelHeight = 2
	}

	dstRect := image.Rect(0, 0, pixelWidth, pixelHeight)

	// 3. 缩放 RGB 通道（LANCZOS，与 Python 一致）
	rgbImg := image.NewRGBA(bounds)
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			rVal := rChannel.GrayAt(x, y).Y
			gVal := gChannel.GrayAt(x, y).Y
			bVal := bChannel.GrayAt(x, y).Y
			rgbImg.SetRGBA(x, y, color.RGBA{R: rVal, G: gVal, B: bVal, A: 255})
		}
	}
	rgbResized := image.NewRGBA(dstRect)
	draw.CatmullRom.Scale(rgbResized, dstRect, rgbImg, bounds, draw.Over, nil)

	// 4. 缩放 Alpha 掩码（最近邻插值保持二值性，与 Python 一致）
	alphaResized := image.NewGray(dstRect)
	draw.NearestNeighbor.Scale(alphaResized, dstRect, alphaMaskSrc, bounds, draw.Over, nil)

	// 5. 提取缩放后的数组
	type rgb struct{ R, G, B uint8 }
	rgbArray := make([][]rgb, pixelHeight)
	alphaMask := make([][]bool, pixelHeight)

	for y := 0; y < pixelHeight; y++ {
		rgbArray[y] = make([]rgb, pixelWidth)
		alphaMask[y] = make([]bool, pixelWidth)
		for x := 0; x < pixelWidth; x++ {
			r32, g32, b32, _ := rgbResized.At(x, y).RGBA()
			rgbArray[y][x] = rgb{R: uint8(r32 >> 8), G: uint8(g32 >> 8), B: uint8(b32 >> 8)}
			alphaMask[y][x] = alphaResized.GrayAt(x, y).Y > 128
		}
	}

	// 6. 生成字符画
	lines := make([]string, 0, pixelHeight/2)
	for y := 0; y < pixelHeight; y += 2 {
		line := ""
		for x := 0; x < pixelWidth; x++ {
			topAlpha := alphaMask[y][x]
			bottomAlpha := false
			if y+1 < pixelHeight {
				bottomAlpha = alphaMask[y+1][x]
			}

			if !(topAlpha && bottomAlpha) {
				if opts.Colored {
					line += "\033[0m "
				} else {
					line += " "
				}
				continue
			}

			top := rgbArray[y][x]
			bottom := rgbArray[y+1][x]

			if opts.Colored {
				line += fmt.Sprintf("\033[38;2;%d;%d;%dm\033[48;2;%d;%d;%dm▀",
					top.R, top.G, top.B,
					bottom.R, bottom.G, bottom.B)
			} else {
				line += "▀"
			}
		}
		if opts.Colored {
			line += "\033[0m"
		}
		lines = append(lines, line)
	}

	return lines
}
