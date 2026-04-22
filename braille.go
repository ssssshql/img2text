package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
)

// BrailleOptions 盲文字符画选项
type BrailleOptions struct {
	OutputWidth     int
	SharpenStrength float64
	ContrastFactor  float64
	Sigma           float64
	K               float64
	AlphaThreshold  int
	Colored         bool
}

// 盲文点阵映射：2x4 网格 -> Unicode 位索引
var dotMap = [8][2]int{
	{0, 0}, {2, 0}, {0, 1}, {2, 1},
	{1, 0}, {3, 0}, {1, 1}, {3, 1},
}

func imageToBraille(img image.Image, opts BrailleOptions) []string {
	if opts.OutputWidth <= 0 {
		opts.OutputWidth = 50
	}
	if opts.SharpenStrength == 0 {
		opts.SharpenStrength = 1.2
	}
	if opts.ContrastFactor == 0 {
		opts.ContrastFactor = 1.5
	}
	if opts.Sigma == 0 {
		opts.Sigma = 3.0
	}
	if opts.K == 0 {
		opts.K = 0.4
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

	// 2. 转为灰度图（与 Python 一致：Image.merge('RGB', (r,g,b)).convert('L')）
	// PIL convert('L') 使用 ITU-R 601-2 系数
	grayImg := image.NewGray(bounds)
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			rVal := rChannel.GrayAt(x, y).Y
			gVal := gChannel.GrayAt(x, y).Y
			bVal := bChannel.GrayAt(x, y).Y
			gray := uint8(0.299*float64(rVal) + 0.587*float64(gVal) + 0.114*float64(bVal) + 0.5)
			grayImg.SetGray(x, y, color.Gray{Y: gray})
		}
	}

	// 3. 边缘增强：锐化（与 Python 一致：PIL UnsharpMask）
	// PIL UnsharpMask: result = original + amount * (original - blurred)
	// percent = 100 * (strength - 1), amount = percent / 100 = strength - 1
	grayArr := make([][]float64, srcH)
	for y := 0; y < srcH; y++ {
		grayArr[y] = make([]float64, srcW)
		for x := 0; x < srcW; x++ {
			grayArr[y][x] = float64(grayImg.GrayAt(x, y).Y)
		}
	}

	if opts.SharpenStrength != 1.0 {
		grayArr = pilUnsharpMask(grayArr, srcW, srcH, 1.0, opts.SharpenStrength-1.0)
	}

	// 对比度增强（与 Python 一致：ImageEnhance.Contrast）
	// PIL ImageEnhance.Contrast: result = (img - mean) * factor + mean
	if opts.ContrastFactor != 1.0 {
		// 计算灰度均值
		var totalMean float64
		pixelCount := float64(srcW * srcH)
		for y := 0; y < srcH; y++ {
			for x := 0; x < srcW; x++ {
				totalMean += grayArr[y][x]
			}
		}
		totalMean /= pixelCount

		for y := 0; y < srcH; y++ {
			for x := 0; x < srcW; x++ {
				v := (grayArr[y][x]-totalMean)*opts.ContrastFactor + totalMean
				v = math.Max(0, math.Min(255, v))
				grayArr[y][x] = v
			}
		}
	}

	// 写回灰度图
	for y := 0; y < srcH; y++ {
		for x := 0; x < srcW; x++ {
			grayImg.SetGray(x, y, color.Gray{Y: uint8(math.Max(0, math.Min(255, grayArr[y][x])))})
		}
	}

	// 4. 计算目标像素尺寸（盲文宽 = output_width，每个盲文字符宽2像素，高4像素）
	pixelWidth := opts.OutputWidth * 2
	pixelHeight := int(float64(pixelWidth) * float64(srcH) / float64(srcW))
	pixelHeight = ((pixelHeight + 3) / 4) * 4 // 调整为4的倍数
	if pixelHeight < 4 {
		pixelHeight = 4
	}

	dstRect := image.Rect(0, 0, pixelWidth, pixelHeight)

	// 5. 缩放灰度图（用于二值化，LANCZOS = CatmullRom）
	grayResized := image.NewGray(dstRect)
	draw.CatmullRom.Scale(grayResized, dstRect, grayImg, bounds, draw.Src, nil)

	// 6. 缩放 RGB 原图（用于取色，与 Python 一致）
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

	// 7. 缩放 Alpha 掩码（最近邻插值保持二值性，与 Python 一致）
	alphaResized := image.NewGray(dstRect)
	draw.NearestNeighbor.Scale(alphaResized, dstRect, alphaMaskSrc, bounds, draw.Src, nil)

	// 8. 提取缩放后的数组
	grayArrResized := make([][]float64, pixelHeight)
	rgbArray := make([][][3]uint8, pixelHeight)
	alphaMaskResized := make([][]bool, pixelHeight)

	for y := 0; y < pixelHeight; y++ {
		grayArrResized[y] = make([]float64, pixelWidth)
		rgbArray[y] = make([][3]uint8, pixelWidth)
		alphaMaskResized[y] = make([]bool, pixelWidth)
		for x := 0; x < pixelWidth; x++ {
			grayArrResized[y][x] = float64(grayResized.GrayAt(x, y).Y)
			r32, g32, b32, _ := rgbResized.At(x, y).RGBA()
			rgbArray[y][x] = [3]uint8{uint8(r32 >> 8), uint8(g32 >> 8), uint8(b32 >> 8)}
			alphaMaskResized[y][x] = alphaResized.GrayAt(x, y).Y > 128
		}
	}

	// 9. 自适应阈值二值化（与 Python 一致）
	// scipy gaussian_filter 使用 reflect 边界模式
	localMean := gaussianFilterReflect(grayArrResized, pixelWidth, pixelHeight, opts.Sigma)
	localStd := gaussianFilterStdReflect(grayArrResized, pixelWidth, pixelHeight, opts.Sigma, localMean)

	// Python: bw = (arr < threshold).astype(np.uint8) * 255
	// bw[ny,nx] == 0 意味着 arr >= threshold（亮部）
	// Python 在亮部画点（bw == 0）
	bw := make([][]bool, pixelHeight) // true = 亮部（arr >= threshold，画点）
	for y := 0; y < pixelHeight; y++ {
		bw[y] = make([]bool, pixelWidth)
		for x := 0; x < pixelWidth; x++ {
			threshold := localMean[y][x] - opts.K*localStd[y][x]
			// Python 检查 bw[ny,nx] == 0 即 arr >= threshold，亮部画点
			bw[y][x] = grayArrResized[y][x] >= threshold
		}
	}

	// 10. 生成盲文字符画
	lines := make([]string, 0, pixelHeight/4)
	for y := 0; y < pixelHeight; y += 4 {
		line := ""
		for x := 0; x < pixelWidth; x += 2 {
			// 检查 2x4 块的 alpha
			opaqueCount := 0
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					ny, nx := y+dy, x+dx
					if ny < pixelHeight && nx < pixelWidth && alphaMaskResized[ny][nx] {
						opaqueCount++
					}
				}
			}
			if opaqueCount < 4 {
				if opts.Colored {
					line += "\033[0m "
				} else {
					line += " "
				}
				continue
			}

			// 计算平均颜色（仅不透明像素）
			var sumR, sumG, sumB int
			count := 0
			for dy := 0; dy < 4; dy++ {
				for dx := 0; dx < 2; dx++ {
					ny, nx := y+dy, x+dx
					if ny < pixelHeight && nx < pixelWidth && alphaMaskResized[ny][nx] {
						sumR += int(rgbArray[ny][nx][0])
						sumG += int(rgbArray[ny][nx][1])
						sumB += int(rgbArray[ny][nx][2])
						count++
					}
				}
			}
			var avgR, avgG, avgB int
			if count > 0 {
				avgR = sumR / count
				avgG = sumG / count
				avgB = sumB / count
			} else {
				avgR, avgG, avgB = 128, 128, 128
			}

			// 生成盲文点阵（与 Python 一致：bw[ny,nx] == 0 时画点，即亮部画点）
			mask := 0
			for bit, pos := range dotMap {
				dy, dx := pos[0], pos[1]
				ny, nx := y+dy, x+dx
				// Python: bw[ny, nx] == 0 表示亮部（arr >= threshold），画点
				// Go: bw[ny][nx] 为 true 表示亮部，画点
				if ny < pixelHeight && nx < pixelWidth && bw[ny][nx] && alphaMaskResized[ny][nx] {
					mask |= (1 << bit)
				}
			}

			if mask == 0 {
				if opts.Colored {
					line += "\033[0m "
				} else {
					line += " "
				}
			} else {
				brailleChar := rune(0x2800 + mask)
				if opts.Colored {
					line += fmt.Sprintf("\033[38;2;%d;%d;%dm%c", avgR, avgG, avgB, brailleChar)
				} else {
					line += string(brailleChar)
				}
			}
		}
		if opts.Colored {
			line += "\033[0m"
		}
		lines = append(lines, line)
	}

	return lines
}

// pilUnsharpMask 模拟 PIL 的 UnsharpMask 滤镜
// PIL 实现: result = original + amount * (original - gaussian_blur(original))
// radius 用于高斯模糊，amount = strength - 1
func pilUnsharpMask(arr [][]float64, w, h int, radius float64, amount float64) [][]float64 {
	// 先做高斯模糊
	sigma := radius / 1.5 // PIL 内部将 radius 近似转换为 sigma
	blurred := gaussianFilterReflect(arr, w, h, sigma)

	result := make([][]float64, h)
	for y := 0; y < h; y++ {
		result[y] = make([]float64, w)
		for x := 0; x < w; x++ {
			v := arr[y][x] + amount*(arr[y][x]-blurred[y][x])
			v = math.Max(0, math.Min(255, v))
			result[y][x] = v
		}
	}
	return result
}

// gaussianFilterReflect 高斯滤波，使用 reflect 边界模式（与 scipy 一致）
func gaussianFilterReflect(arr [][]float64, w, h int, sigma float64) [][]float64 {
	result := make([][]float64, h)
	for y := 0; y < h; y++ {
		result[y] = make([]float64, w)
	}

	// 生成高斯核
	radius := int(math.Ceil(sigma * 3))
	if radius < 1 {
		radius = 1
	}
	kernel := make([]float64, 2*radius+1)
	sum := 0.0
	for i := -radius; i <= radius; i++ {
		v := math.Exp(-float64(i*i) / (2 * sigma * sigma))
		kernel[i+radius] = v
		sum += v
	}
	for i := range kernel {
		kernel[i] /= sum
	}

	// reflect 边界索引函数
	reflectIdx := func(idx, size int) int {
		if idx < 0 {
			return -idx
		}
		if idx >= size {
			return 2*size - idx - 2
		}
		return idx
	}

	// 水平方向
	temp := make([][]float64, h)
	for y := 0; y < h; y++ {
		temp[y] = make([]float64, w)
		for x := 0; x < w; x++ {
			v := 0.0
			for i := -radius; i <= radius; i++ {
				xx := reflectIdx(x+i, w)
				v += arr[y][xx] * kernel[i+radius]
			}
			temp[y][x] = v
		}
	}

	// 垂直方向
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := 0.0
			for i := -radius; i <= radius; i++ {
				yy := reflectIdx(y+i, h)
				v += temp[yy][x] * kernel[i+radius]
			}
			result[y][x] = v
		}
	}

	return result
}

// gaussianFilterStdReflect 高斯滤波求局部标准差（reflect 边界模式）
func gaussianFilterStdReflect(arr [][]float64, w, h int, sigma float64, localMean [][]float64) [][]float64 {
	// 计算 (arr - localMean)^2
	sqDiff := make([][]float64, h)
	for y := 0; y < h; y++ {
		sqDiff[y] = make([]float64, w)
		for x := 0; x < w; x++ {
			d := arr[y][x] - localMean[y][x]
			sqDiff[y][x] = d * d
		}
	}

	// 对平方差做高斯滤波（reflect 边界模式）
	filteredSq := gaussianFilterReflect(sqDiff, w, h, sigma)

	result := make([][]float64, h)
	for y := 0; y < h; y++ {
		result[y] = make([]float64, w)
		for x := 0; x < w; x++ {
			result[y][x] = math.Sqrt(filteredSq[y][x])
		}
	}
	return result
}
