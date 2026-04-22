# Img2Text 图片转字符画 (Go 版)

<div align=left>
    <img src="https://img.shields.io/badge/Go-1.21%2B-blue"/>
    <img src="https://img.shields.io/github/license/ssssshql/img2text"/>
    <img src="https://img.shields.io/github/stars/ssssshql/img2text"/>
</div>

将图片转换为终端字符画的命令行工具，支持 **ASCII 字符**、**盲文点阵 (Braille)** 和 **半色块 (▀)** 三种风格。

## ✨ 特性

- 🎨 **全彩色输出** – 支持 ANSI 24 位真彩色，可输出高度还原原始色彩的字符画。
- 🖼️ **透明支持** – 自动识别透明区域，支持自定义 Alpha 阈值和背景填充。
- 🔠 **三种渲染模式** – 支持 ASCII、盲文 (高分辨率)、半色块 (像素风) 三种模式。
- 🚀 **高性能** – 基于 Go 语言实现，支持高质量图像缩放 (Catmull-Rom) 和并发安全处理。

## 📦 依赖与构建

需要 [Go 1.21+](https://go.dev/) 环境。

### 克隆与构建

```bash
git clone https://github.com/MurthiNext/img2text.git
cd img2text

# 1. 生成 Windows 图标资源 (可选)
go install github.com/akavel/rsrc@latest
rsrc -ico icon.ico -o rsrc.syso

# 2. 编译并移除调试信息
go build -ldflags="-s -w" -o img2text.exe .

# 3. 使用 UPX 压缩 (需已安装 upx)
upx --best --lzma img2text.exe
```

## 🚀 命令行使用

```bash
img2text.exe <图片路径> [flags]
```

### 常用参数 (Flags)

| 短参数 | 长参数 | 说明 | 默认值 |
| :--- | :--- | :--- | :--- |
| `-w` | `--width` | 输出字符宽度 | `50` |
| `-c` | `--colored` | 开启彩色输出 (ANSI 颜色码) | `false` |
| `-a` | `--alpha-threshold` | Alpha 通道阈值 (0-255)，低于此值视为透明 | `128` |
| `-o` | `--output` | 输出文件的前缀名 | (空) |
|      | `--mode` | 输出模式: `all`, `ascii`, `braille`, `colorblocks` | `all` |
|      | `--no-file` | 不输出到 .txt 文件，仅在终端显示 | `false` |

### 使用示例

1. **基本转换 (默认黑白)**:
   ```bash
   img2text.exe photo.png
   ```

2. **开启彩色并设置宽度为 80**:
   ```bash
   img2text.exe photo.png -c -w 80
   ```

3. **仅输出盲文字符画并自定义透明阈值**:
   ```bash
   img2text.exe photo.png --mode braille -a 50
   ```

4. **指定输出文件前缀**:
   ```bash
   img2text.exe photo.png -o result
   # 将生成 result_ascii.txt, result_braille.txt, result_colorblocks.txt
   ```

## 🖥️ 终端兼容性

- **真彩色支持**: 建议使用 Windows Terminal, iTerm2, 或现代 Linux 终端以获得最佳彩色效果。
- **字体**: 盲文模式依赖 Unicode 盲文区块 (`U+2800–U+28FF`)，请确保终端字体支持该区块。

## 📄 许可证

本项目采用 **MIT 许可证**。详情请参阅 [LICENSE](LICENSE) 文件。
