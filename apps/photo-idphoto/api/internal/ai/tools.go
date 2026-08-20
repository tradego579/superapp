package ai

import (
	"errors"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"github.com/google/uuid"
)

// Recolor 分割换底，保持原尺寸，返回产物路径
func Recolor(src image.Image, background, outDir string) (string, error) {
	mask, err := Matte(src)
	if err != nil {
		return "", err
	}
	mask = blurGray(mask, 1.0)
	bg := parseBackground(background)
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			a := float64(mask.Pix[y*mask.Stride+x]) / 255.0
			r, g, bl, _ := src.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out.SetNRGBA(x, y, color.NRGBA{
				R: uint8(float64(r>>8)*a + float64(bg.R)*(1-a) + 0.5),
				G: uint8(float64(g>>8)*a + float64(bg.G)*(1-a) + 0.5),
				B: uint8(float64(bl>>8)*a + float64(bg.B)*(1-a) + 0.5),
				A: 255,
			})
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(outDir, time.Now().Format("20060102")+"_"+uuid.NewString()+".jpg")
	if err := saveJPEG(out, path, 95); err != nil {
		return "", err
	}
	return path, nil
}

// Layout 6 寸相纸（1200×1800）排版：6 张 = 2列3行，8 张 = 2列4行
func Layout(src image.Image, count, photoW, photoH int, outDir string) (string, error) {
	if photoW <= 0 || photoH <= 0 {
		return "", errors.New("invalid photo size")
	}
	cols, rows := 2, 3
	if count >= 8 {
		cols, rows = 2, 4
	}
	total := cols * rows
	if count > total {
		count = total
	}
	paperW, paperH := 1200, 1800
	paper := imaging.New(paperW, paperH, color.NRGBA{R: 255, G: 255, B: 255, A: 255})

	// 等间距：四周与中间间距一致
	marginX := (paperW - cols*photoW) / (cols + 1)
	marginY := (paperH - rows*photoH) / (rows + 1)
	if marginX < 0 {
		marginX = 0
	}
	if marginY < 0 {
		marginY = 0
	}
	photo := imaging.Resize(src, photoW, photoH, imaging.Lanczos)
	for i := 0; i < count; i++ {
		col := i % cols
		row := i / cols
		x := marginX + col*(photoW+marginX)
		y := marginY + row*(photoH+marginY)
		paper = imaging.Paste(paper, photo, image.Pt(x, y))
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", err
	}
	path := filepath.Join(outDir, time.Now().Format("20060102")+"_"+uuid.NewString()+".jpg")
	if err := saveJPEG(paper, path, 95); err != nil {
		return "", err
	}
	return path, nil
}
