# img2text

`img2text` 是一个使用 Go 语言编写的命令行工具，能够将图片（支持 PNG、JPG、WebP 格式）转换为不同风格的字符画，包括 ASCII 艺术、盲文字符（Braille）以及彩色半色块。

## 项目概览

- **核心功能**:
  - **ASCII**: 将图像像素映射到指定的 ASCII 字符集，根据亮度选择字符。
  - **Braille**: 利用 Unicode 盲文字符（2x4 点阵）实现高分辨率的二值化字符画，支持锐化和对比度调节。
  - **ColorBlocks**: 使用 `▀`（上办色块）字符，结合 ANSI 24 位彩色编码实现像素化的彩色输出。
- **技术栈**:
  - 编程语言: Go 1.21+
  - 命令行框架: [Cobra](https://github.com/spf13/cobra)
  - 图像处理: 标准库 `image` 及 `golang.org/x/image` (用于 WebP 支持和高质量缩放)

## 构建与运行

### 构建
```bash
# 1. 生成图标资源 (仅 Windows)
go install github.com/akavel/rsrc@latest
rsrc -ico icon.ico -o rsrc.syso

# 2. 编译 (使用 ldflags 减小体积)
go build -ldflags="-s -w" -o img2text.exe .

# 3. UPX 压缩 (进一步压缩体积)
upx --best --lzma img2text.exe
```
*(注：项目中包含 `rsrc.syso`，在 Windows 下构建会自动嵌入图标)*

### 运行
```bash
# 基本用法 (默认黑白)
go run main.go path/to/image.png

# 开启彩色输出 (-c) 并指定宽度 (-w)
go run main.go photo.jpg -w 100 -c

# 仅输出盲文字符画并自定义透明阈值 (-a)
go run main.go image.webp --mode braille -a 50 -o result
```

### 常用参数 (Flags)
- `-w, --width`: 输出字符宽度（默认 50）
- `-c, --colored`: 开启彩色输出 (ANSI 颜色码，默认 false)
- `-a, --alpha-threshold`: Alpha 通道阈值 (0-255，默认 128)
- `--mode`: 输出模式 (`all`, `ascii`, `braille`, `colorblocks`)
- `-o, --output`: 指定输出文件前缀

## 开发规范

- **文件组织**:
  - `main.go`: 命令行解析与流程控制。
  - `asciichr.go`: ASCII 转换逻辑。
  - `braille.go`: 盲文转换逻辑（包含图像预处理）。
  - `colorblocks.go`: 半色块转换逻辑。
- **扩展建议**:
  - 如需添加新的转换风格，请参考 `imageTo<Type>` 的函数签名并在 `main.go` 中集成。
  - 图像处理逻辑中，Alpha 通道的处理遵循背景合成后再处理的原则。
- **测试**:
  - 目前项目中尚未建立自动化测试（TODO）。建议针对各转换引擎的像素映射逻辑编写单元测试。
