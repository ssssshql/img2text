package main

import (
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	"github.com/spf13/cobra"
	_ "golang.org/x/image/webp"
)

var (
	// 通用参数
	flagWidth          int
	flagColored        bool
	flagNoColor        bool
	flagAlphaThreshold int
	flagOutput         string
	flagNoFile         bool

	// ASCII 专用
	flagCharSet string
	flagBgColor string
	flagInvert  bool

	// Braille 专用
	flagSharpenStrength float64
	flagContrastFactor  float64
	flagSigma           float64
	flagK               float64

	// ColorBlocks 专用
	flagScale float64

	// 输出模式
	flagMode string // all, ascii, braille, colorblocks
)

var version = "1.0.0"

const (
	clrReset  = "\033[0m"
	clrBold   = "\033[1m"
	clrCyan   = "\033[36m"
	clrGreen  = "\033[32m"
	clrYellow = "\033[33m"
)

var rootCmd = &cobra.Command{
	Use:   "img2text <图片路径>",
	Short: "将图片转换为字符画（ASCII / 盲文 / 半色块）",
	Long: clrBold + clrCyan + `img2text - 图片转字符画工具` + clrReset + `
支持 ` + clrGreen + `PNG、JPG、WebP` + clrReset + ` 格式，输出三种风格的字符画：
  ` + clrYellow + `ascii:` + clrReset + `      ASCII 字符画
  ` + clrYellow + `braille:` + clrReset + `    盲文字符画（自适应阈值二值化）
  ` + clrYellow + `colorblocks:` + clrReset + ` 半色块字符画（▀）`,
	Example: `  ` + clrGreen + `img2text photo.png` + clrReset + `                    # 默认宽度50，纯文本输出
  ` + clrGreen + `img2text photo.png -c` + clrReset + `                 # 开启彩色输出
  ` + clrGreen + `img2text photo.png -w 80 -c` + clrReset + `           # 宽度80字符，彩色输出
  ` + clrGreen + `img2text photo.png --mode braille` + clrReset + `     # 仅输出盲文字符画
  ` + clrGreen + `img2text photo.png -o output` + clrReset + `          # 输出文件前缀为 output`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return cmd.Help()
		}
		return run(cmd, args)
	},
}

func init() {
	rootCmd.Version = version

	// 自定义帮助模板
	rootCmd.SetUsageTemplate(clrBold + clrYellow + "Usage:" + clrReset + `
  {{.UseLine}}

` + clrBold + clrYellow + "Examples:" + clrReset + `
{{.Example}}

` + clrBold + clrYellow + "Flags:" + clrReset + `
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}

` + clrBold + clrYellow + "Additional Info:" + clrReset + `
  使用 --help 查看更多参数详情
`)

	// 通用参数
	rootCmd.Flags().IntVarP(&flagWidth, "width", "w", 50, "输出字符宽度")
	rootCmd.Flags().BoolVarP(&flagColored, "colored", "c", false, "彩色输出（ANSI 颜色码）")
	rootCmd.Flags().BoolVar(&flagNoColor, "no-color", false, "禁用彩色输出")
	rootCmd.Flags().IntVarP(&flagAlphaThreshold, "alpha-threshold", "a", 128, "Alpha 通道阈值（0~255），低于此值视为透明")
	rootCmd.Flags().StringVarP(&flagOutput, "output", "o", "", "输出文件前缀（默认为 a/b/c.txt）")
	rootCmd.Flags().BoolVar(&flagNoFile, "no-file", false, "不输出到文件")
	rootCmd.Flags().StringVar(&flagMode, "mode", "all", "输出模式: all, ascii, braille, colorblocks")

	// ASCII 专用
	rootCmd.Flags().StringVar(&flagCharSet, "charset", " .:-=+*#%@", "ASCII 字符集（按亮度从暗到亮）")
	rootCmd.Flags().StringVar(&flagBgColor, "bgcolor", "0,0,0", "背景色 R,G,B（用于填充透明区域）")
	rootCmd.Flags().BoolVar(&flagInvert, "invert", false, "反转亮度")

	// Braille 专用
	rootCmd.Flags().Float64Var(&flagSharpenStrength, "sharpen", 1.2, "锐化强度（1.0=无变化，大于1增强）")
	rootCmd.Flags().Float64Var(&flagContrastFactor, "contrast", 1.5, "对比度增强因子（1.0=不变）")
	rootCmd.Flags().Float64Var(&flagSigma, "sigma", 3.0, "高斯滤波 sigma（控制局部区域大小）")
	rootCmd.Flags().Float64Var(&flagK, "k", 0.4, "阈值偏移系数")

	// ColorBlocks 专用
	rootCmd.Flags().Float64Var(&flagScale, "scale", 1.0, "半色块高度缩放因子")

	rootCmd.MarkFlagFilename("charset")
}

func run(cmd *cobra.Command, args []string) error {
	imgPath := args[0]

	// 解析 no-color 覆盖 color
	colored := flagColored && !flagNoColor

	// 解析背景色
	bgColor, err := parseRGB(flagBgColor)
	if err != nil {
		return fmt.Errorf("无效的背景色: %v", err)
	}

	// 验证 mode
	mode := strings.ToLower(flagMode)
	if mode != "all" && mode != "ascii" && mode != "braille" && mode != "colorblocks" {
		return fmt.Errorf("无效的输出模式: %s (可选: all, ascii, braille, colorblocks)", mode)
	}

	// 打开图片
	f, err := os.Open(imgPath)
	if err != nil {
		return fmt.Errorf("无法打开图片 %s: %v", imgPath, err)
	}
	defer f.Close()

	img, _, err := image.Decode(f)
	if err != nil {
		return fmt.Errorf("无法解码图片: %v", err)
	}

	// 生成各类型字符画
	var asciiResult, brailleResult, colorBlocksResult []string

	if mode == "all" || mode == "ascii" {
		asciiResult = imageToASCIICHr(img, ASCIIOptions{
			OutputWidth:    flagWidth,
			CharSet:        flagCharSet,
			BgColor:        bgColor,
			AlphaThreshold: flagAlphaThreshold,
			Invert:         flagInvert,
			Colored:        colored,
		})
	}

	if mode == "all" || mode == "braille" {
		brailleResult = imageToBraille(img, BrailleOptions{
			OutputWidth:     flagWidth,
			SharpenStrength: flagSharpenStrength,
			ContrastFactor:  flagContrastFactor,
			Sigma:           flagSigma,
			K:               flagK,
			AlphaThreshold:  flagAlphaThreshold,
			Colored:         colored,
		})
	}

	if mode == "all" || mode == "colorblocks" {
		colorBlocksResult = imageToColorBlocks(img, ColorBlocksOptions{
			OutputWidth:    flagWidth,
			Scale:          flagScale,
			AlphaThreshold: flagAlphaThreshold,
			Colored:        colored,
		})
	}

	// 终端输出
	if mode == "all" {
		maxLen := max(len(asciiResult), len(brailleResult), len(colorBlocksResult))
		for i := 0; i < maxLen; i++ {
			a, b, c := "", "", ""
			if i < len(asciiResult) {
				a = asciiResult[i]
			}
			if i < len(brailleResult) {
				b = brailleResult[i]
			}
			if i < len(colorBlocksResult) {
				c = colorBlocksResult[i]
			}
			fmt.Println(a + "   " + b + "   " + c)
		}
	} else {
		var lines []string
		switch mode {
		case "ascii":
			lines = asciiResult
		case "braille":
			lines = brailleResult
		case "colorblocks":
			lines = colorBlocksResult
		}
		for _, line := range lines {
			fmt.Println(line)
		}
	}

	// 写文件
	if !flagNoFile {
		prefix := flagOutput
		if prefix == "" {
			switch mode {
			case "all":
				prefix = ""
			case "ascii":
				prefix = "ascii"
			case "braille":
				prefix = "braille"
			case "colorblocks":
				prefix = "colorblocks"
			}
		}

		if mode == "all" {
			if prefix != "" {
				writeLines(prefix+"_ascii.txt", asciiResult)
				writeLines(prefix+"_braille.txt", brailleResult)
				writeLines(prefix+"_colorblocks.txt", colorBlocksResult)
			} else {
				writeLines("a.txt", asciiResult)
				writeLines("b.txt", brailleResult)
				writeLines("c.txt", colorBlocksResult)
			}
		} else {
			var lines []string
			var filename string
			switch mode {
			case "ascii":
				lines = asciiResult
				filename = prefix + "_ascii.txt"
			case "braille":
				lines = brailleResult
				filename = prefix + "_braille.txt"
			case "colorblocks":
				lines = colorBlocksResult
				filename = prefix + "_colorblocks.txt"
			}
			if prefix == "" {
				switch mode {
				case "ascii":
					filename = "a.txt"
				case "braille":
					filename = "b.txt"
				case "colorblocks":
					filename = "c.txt"
				}
			}
			writeLines(filename, lines)
		}
	}

	return nil
}

func parseRGB(s string) (color.RGBA, error) {
	parts := strings.Split(s, ",")
	if len(parts) != 3 {
		return color.RGBA{}, fmt.Errorf("格式应为 R,G,B，如 0,0,0")
	}
	var rgb [3]uint8
	for i, p := range parts {
		var v int
		if _, err := fmt.Sscanf(strings.TrimSpace(p), "%d", &v); err != nil {
			return color.RGBA{}, fmt.Errorf("无效数值: %s", p)
		}
		if v < 0 || v > 255 {
			return color.RGBA{}, fmt.Errorf("数值超出范围 (0~255): %d", v)
		}
		rgb[i] = uint8(v)
	}
	return color.RGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: 255}, nil
}

func max(a, b, c int) int {
	m := a
	if b > m {
		m = b
	}
	if c > m {
		m = c
	}
	return m
}

func writeLines(filename string, lines []string) {
	f, err := os.Create(filename)
	if err != nil {
		fmt.Fprintf(os.Stderr, "警告: 无法创建文件 %s: %v\n", filename, err)
		return
	}
	defer f.Close()

	for i, line := range lines {
		if i > 0 {
			f.WriteString("\n")
		}
		f.WriteString(line)
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
