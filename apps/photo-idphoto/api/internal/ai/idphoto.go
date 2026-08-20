package ai

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// Options 证件照生成选项
type Options struct {
	Width      int
	Height     int
	Background string // red/blue/white/#RRGGBB
	Beautify   bool
	Watermark  bool
	HD         bool
	ClothPath  string
	OutDir     string
}

// Generate 生成证件照，返回 (resultPath, hdPath, ms, err)
func Generate(src image.Image, opts Options) (string, string, int64, error) {
	start := time.Now()
	if opts.Width <= 0 || opts.Height <= 0 {
		return "", "", 0, errors.New("invalid target size")
	}
	if opts.OutDir == "" {
		opts.OutDir = "./uploads"
	}

	// 1. 长边超过 MaxSide 先等比缩小
	b := src.Bounds()
	maxSide := getCfg().MaxSide
	if maxSide <= 0 {
		maxSide = 1280
	}
	longest := b.Dx()
	if b.Dy() > longest {
		longest = b.Dy()
	}
	work := src
	if longest > maxSide {
		if b.Dx() >= b.Dy() {
			work = imaging.Resize(src, maxSide, 0, imaging.Lanczos)
		} else {
			work = imaging.Resize(src, 0, maxSide, imaging.Lanczos)
		}
	}

	// 2. 抠图
	mask, err := Matte(work)
	if err != nil {
		return "", "", 0, err
	}
	// alpha 1px 高斯柔化
	mask = blurGray(mask, 1.0)

	// 3. 简化换装：按最大人脸框估计位置叠加服装模板
	faces := DetectFaces(work)
	if opts.ClothPath != "" {
		if _, err := os.Stat(opts.ClothPath); err == nil {
			if cloth, err := imaging.Open(opts.ClothPath); err == nil && len(faces) > 0 {
				f := faces[0]
				tplW := int(float64(f.Size) * 1.9)
				if tplW > 0 {
					tpl := imaging.Resize(cloth, tplW, 0, imaging.Lanczos)
					topY := f.Row + f.Size/2 + int(float64(f.Size)*0.05)
					leftX := f.Col - tplW/2
					// 模板叠加到人物层，模板 alpha 与人物 alpha 取 max 合成
					tplB := tpl.Bounds()
					for y := 0; y < tplB.Dy(); y++ {
						dy := topY + y
						if dy < 0 || dy >= mask.Bounds().Dy() {
							continue
						}
						for x := 0; x < tplB.Dx(); x++ {
							dx := leftX + x
							if dx < 0 || dx >= mask.Bounds().Dx() {
								continue
							}
							_, _, _, a := tpl.At(tplB.Min.X+x, tplB.Min.Y+y).RGBA()
							ta := uint8(a >> 8)
							i := dy*mask.Stride + dx
							if ta > mask.Pix[i] {
								mask.Pix[i] = ta
							}
						}
					}
					// 服装像素先贴到人物层（底图）
					base := imaging.Clone(work)
					draw.DrawMask(base, image.Rect(leftX, topY, leftX+tplB.Dx(), topY+tplB.Dy()),
						tpl, tplB.Min, tpl, tplB.Min, draw.Over)
					work = base
				}
			}
		}
	}

	// 4. 换底（alpha 混合）
	bg := parseBackground(opts.Background)
	wb := work.Bounds()
	w, h := wb.Dx(), wb.Dy()
	composed := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := float64(mask.Pix[y*mask.Stride+x]) / 255.0
			r, g, bl, _ := work.At(wb.Min.X+x, wb.Min.Y+y).RGBA()
			rr := float64(r>>8)*a + float64(bg.R)*(1-a)
			gg := float64(g>>8)*a + float64(bg.G)*(1-a)
			bb := float64(bl>>8)*a + float64(bg.B)*(1-a)
			composed.SetNRGBA(x, y, color.NRGBA{R: uint8(rr + 0.5), G: uint8(gg + 0.5), B: uint8(bb + 0.5), A: 255})
		}
	}

	// 5. 智能裁切：以最大人脸为锚，脸高约占总高 58%，头顶距上边约 10%，水平居中
	var out *image.NRGBA
	if len(faces) > 0 {
		f := faces[0]
		faceH := float64(f.Size)
		cropH := faceH / 0.58
		cropW := cropH * float64(opts.Width) / float64(opts.Height)
		top := float64(f.Row) - faceH/2 - cropH*0.10
		left := float64(f.Col) - cropW/2
		// 边界 clamp
		if cropW > float64(w) {
			ratio := float64(w) / cropW
			cropW, cropH = float64(w), cropH*ratio
		}
		if cropH > float64(h) {
			ratio := float64(h) / cropH
			cropW, cropH = cropW*ratio, float64(h)
		}
		left = clamp(left, 0, float64(w)-cropW)
		top = clamp(top, 0, float64(h)-cropH)
		cropRect := image.Rect(int(left), int(top), int(left+cropW), int(top+cropH))
		cropped := imaging.Crop(composed, cropRect)
		out = imaging.Resize(cropped, opts.Width, opts.Height, imaging.Lanczos)
	} else {
		out = imaging.Fill(composed, opts.Width, opts.Height, imaging.Center, imaging.Lanczos)
	}

	// 6. 美颜：前景区域磨皮 + 提亮
	if opts.Beautify {
		out = beautify(out, mask, wb, cropInfo(len(faces) > 0, faces, w, h, opts))
	}

	// 7. 水印
	if opts.Watermark {
		out = addWatermark(out)
	}

	// 8. 保存
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return "", "", 0, err
	}
	name := time.Now().Format("20060102") + "_" + uuid.NewString()
	resultPath := filepath.Join(opts.OutDir, name+".jpg")
	if err := saveJPEG(out, resultPath, 95); err != nil {
		return "", "", 0, err
	}
	hdPath := ""
	if opts.HD {
		hdImg := imaging.Resize(out, opts.Width*2, opts.Height*2, imaging.Lanczos)
		hdPath = filepath.Join(opts.OutDir, name+"_hd.jpg")
		if err := saveJPEG(hdImg, hdPath, 95); err != nil {
			hdPath = ""
		}
	}
	return resultPath, hdPath, time.Since(start).Milliseconds(), nil
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func parseBackground(s string) color.NRGBA {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "red":
		return color.NRGBA{R: 0xD9, G: 0x00, B: 0x1B, A: 255}
	case "blue":
		return color.NRGBA{R: 0x43, G: 0x8E, B: 0xDB, A: 255}
	case "white", "":
		return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 255}
	}
	s = strings.TrimPrefix(strings.TrimSpace(s), "#")
	if len(s) == 6 {
		var r, g, b int64
		if _, err := fmt.Sscanf(s, "%02x%02x%02x", &r, &g, &b); err == nil {
			return color.NRGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
		}
	}
	return color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 255}
}

// cropInfo 返回生成裁切矩形（用于美颜前景对齐）；无脸时返回整图
func cropInfo(hasFace bool, faces []Face, w, h int, opts Options) image.Rectangle {
	if !hasFace {
		return image.Rect(0, 0, w, h)
	}
	f := faces[0]
	faceH := float64(f.Size)
	cropH := faceH / 0.58
	cropW := cropH * float64(opts.Width) / float64(opts.Height)
	top := float64(f.Row) - faceH/2 - cropH*0.10
	left := float64(f.Col) - cropW/2
	if cropW > float64(w) {
		ratio := float64(w) / cropW
		cropW, cropH = float64(w), cropH*ratio
	}
	if cropH > float64(h) {
		ratio := float64(h) / cropH
		cropW, cropH = cropW*ratio, float64(h)
	}
	left = clamp(left, 0, float64(w)-cropW)
	top = clamp(top, 0, float64(h)-cropH)
	return image.Rect(int(left), int(top), int(left+cropW), int(top+cropH))
}

// beautify 对前景区域做磨皮（模糊与原图按 alpha 混合）+ 提亮
func beautify(out *image.NRGBA, mask *image.Gray, workBounds image.Rectangle, crop image.Rectangle) *image.NRGBA {
	ob := out.Bounds()
	w, h := ob.Dx(), ob.Dy()
	blurred := imaging.Blur(out, 2.0)
	// mask 坐标系（工作图）→ 裁切 → 输出坐标系的映射
	sw := float64(crop.Dx()) / float64(w)
	sh := float64(crop.Dy()) / float64(h)
	res := image.NewNRGBA(ob)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			mx := crop.Min.X + int(float64(x)*sw)
			my := crop.Min.Y + int(float64(y)*sh)
			var a uint8
			if mx >= 0 && my >= 0 && mx < mask.Bounds().Dx() && my < mask.Bounds().Dy() {
				a = mask.Pix[my*mask.Stride+mx]
			}
			if a > 200 {
				// 强前景：70% 模糊 + 30% 原图（磨皮感）
				o := out.NRGBAAt(x, y)
				bl := blurred.NRGBAAt(x, y)
				res.SetNRGBA(x, y, color.NRGBA{
					R: uint8(float64(o.R)*0.3 + float64(bl.R)*0.7),
					G: uint8(float64(o.G)*0.3 + float64(bl.G)*0.7),
					B: uint8(float64(o.B)*0.3 + float64(bl.B)*0.7),
					A: 255,
				})
			} else {
				res.SetNRGBA(x, y, out.NRGBAAt(x, y))
			}
		}
	}
	return imaging.AdjustBrightness(res, 3)
}

// watermarkFont 优先 assets/fonts 下的 CJK 字体，否则 goregular
func watermarkFont() (font.Face, string) {
	text := "ID PHOTO PREVIEW"
	var ttf []byte
	matches, _ := filepath.Glob("assets/fonts/*.ttf")
	if otf, _ := filepath.Glob("assets/fonts/*.otf"); len(otf) > 0 {
		matches = append(matches, otf...)
	}
	for _, m := range matches {
		if data, err := os.ReadFile(m); err == nil {
			ttf = data
			text = "智能证件照·预览"
			break
		}
	}
	if ttf == nil {
		ttf = goregular.TTF
	}
	f, err := opentype.Parse(ttf)
	if err != nil {
		f, _ = opentype.Parse(goregular.TTF)
		text = "ID PHOTO PREVIEW"
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 28, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return nil, ""
	}
	return face, text
}

// addWatermark 斜向 30° 平铺半透明文字
func addWatermark(img *image.NRGBA) *image.NRGBA {
	face, text := watermarkFont()
	if face == nil {
		return img
	}
	defer face.Close()

	// 渲染单行文字到 RGBA
	d := &font.Drawer{Face: face}
	tw := d.MeasureString(text).Ceil()
	th := 40
	tile := image.NewRGBA(image.Rect(0, 0, tw+20, th))
	d = &font.Drawer{
		Dst:  tile,
		Src:  image.NewUniform(color.NRGBA{R: 255, G: 255, B: 255, A: 110}),
		Face: face,
		Dot:  fixed.P(10, th-10),
	}
	d.DrawString(text)
	rot := imaging.Rotate(tile, 30, color.NRGBA{})

	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	overlay := image.NewRGBA(b)
	stepX := rot.Bounds().Dx() + 40
	stepY := rot.Bounds().Dy() + 40
	if stepX < 1 {
		stepX = 1
	}
	for y := -rot.Bounds().Dy(); y < h+rot.Bounds().Dy(); y += stepY {
		for x := -rot.Bounds().Dx(); x < w+rot.Bounds().Dx(); x += stepX {
			draw.Draw(overlay, image.Rect(x, y, x+rot.Bounds().Dx(), y+rot.Bounds().Dy()),
				rot, rot.Bounds().Min, draw.Over)
		}
	}
	out := image.NewRGBA(b)
	draw.Draw(out, b, img, b.Min, draw.Src)
	draw.Draw(out, b, overlay, b.Min, draw.Over)
	nrgba := image.NewNRGBA(b)
	draw.Draw(nrgba, b, out, b.Min, draw.Src)
	return nrgba
}

func saveJPEG(img image.Image, path string, quality int) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return jpeg.Encode(f, img, &jpeg.Options{Quality: quality})
}
