package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
)

const defaultCharSet = " .:-=+*#%@"

func getCharForBrightness(brightness uint8, charSet string) rune {
	idx := int(float64(brightness) / 255.0 * float64(len([]rune(charSet))-1))
	return []rune(charSet)[idx]
}

type ASCIIOptions struct {
	OutputWidth    int
	CharSet        string
	BgColor        color.RGBA
	AlphaThreshold int
	Invert         bool
	Colored        bool
}

func imageToASCIICHr(img image.Image, opts ASCIIOptions) []string {
	if opts.CharSet == "" {
		opts.CharSet = defaultCharSet
	}
	if opts.OutputWidth <= 0 {
		opts.OutputWidth = 50
	}
	if opts.AlphaThreshold == 0 {
		opts.AlphaThreshold = 128
	}

	bounds := img.Bounds()
	srcW, srcH := bounds.Dx(), bounds.Dy()

	// 1. 从原图提取 alpha mask
	srcAlphaMask := make([][]bool, srcH)
	for y := 0; y < srcH; y++ {
		srcAlphaMask[y] = make([]bool, srcW)
		for x := 0; x < srcW; x++ {
			_, _, _, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			srcAlphaMask[y][x] = int(a>>8) > opts.AlphaThreshold
		}
	}

	// 2. 背景合成（透明区域填充背景色，与 Python 的 Image.alpha_composite 一致）
	bgImg := image.NewRGBA(bounds)
	draw.Draw(bgImg, bounds, &image.Uniform{opts.BgColor}, image.Point{}, draw.Src)
	draw.Draw(bgImg, bounds, img, bounds.Min, draw.Over)

	// 3. 缩放（与 Python 一致：aspectRatio=0.5）
	aspectRatio := 0.5
	pixelWidth := opts.OutputWidth
	pixelHeight := int(float64(pixelWidth) * float64(srcH) / float64(srcW) * aspectRatio)
	if pixelHeight < 1 {
		pixelHeight = 1
	}

	// 缩放合成后的 RGB 图（LANCZOS = CatmullRom）
	resized := image.NewRGBA(image.Rect(0, 0, pixelWidth, pixelHeight))
	draw.CatmullRom.Scale(resized, resized.Bounds(), bgImg, bounds, draw.Over, nil)

	// 4. 缩放 alpha mask（最近邻插值保持二值性，与 Python 一致）
	alphaMaskImg := image.NewGray(image.Rect(0, 0, srcW, srcH))
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			if srcAlphaMask[y][x] {
				alphaMaskImg.SetGray(x, y, color.Gray{Y: 255})
			} else {
				alphaMaskImg.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}
	alphaResized := image.NewGray(image.Rect(0, 0, pixelWidth, pixelHeight))
	draw.NearestNeighbor.Scale(alphaResized, alphaResized.Bounds(), alphaMaskImg, alphaMaskImg.Bounds(), draw.Over, nil)

	alphaResizedArr := make([][]bool, pixelHeight)
	for y := 0; y < pixelHeight; y++ {
		alphaResizedArr[y] = make([]bool, pixelWidth)
		for x := 0; x < pixelWidth; x++ {
			alphaResizedArr[y][x] = alphaResized.GrayAt(x, y).Y > 128
		}
	}

	charSetRunes := []rune(opts.CharSet)

	// 5. 生成字符画
	lines := make([]string, 0, pixelHeight)
	for y := 0; y < pixelHeight; y++ {
		line := ""
		for x := 0; x < pixelWidth; x++ {
			if !alphaResizedArr[y][x] {
				if opts.Colored {
					line += "\033[0m "
				} else {
					line += " "
				}
				continue
			}

			r32, g32, b32, _ := resized.At(x, y).RGBA()
			rVal := uint8(r32 >> 8)
			gVal := uint8(g32 >> 8)
			bVal := uint8(b32 >> 8)

			brightness := 0.299*float64(rVal) + 0.587*float64(gVal) + 0.114*float64(bVal)
			if opts.Invert {
				brightness = 255 - brightness
			}
			brightness = math.Max(0, math.Min(255, brightness))

			idx := int(brightness / 255.0 * float64(len(charSetRunes)-1))
			asciiChar := charSetRunes[idx]

			if opts.Colored {
				line += fmt.Sprintf("\033[38;2;%d;%d;%dm%c", rVal, gVal, bVal, asciiChar)
			} else {
				line += string(asciiChar)
			}
		}
		if opts.Colored {
			line += "\033[0m"
		}
		lines = append(lines, line)
	}

	return lines
}
