package ai

import (
	"image"
	"os"
	"sort"
	"sync"

	"github.com/disintegration/imaging"
	"github.com/esimov/pigo/core"
)

// Face 检测到的人脸（坐标均为原图坐标系；Row/Col 为框中心，Size 为边长）
type Face struct {
	Row   int     `json:"row"`
	Col   int     `json:"col"`
	Size  int     `json:"size"`
	Score float32 `json:"score"`
}

// Box 返回人脸框 [x, y, w, h]
func (f Face) Box() [4]int {
	half := f.Size / 2
	return [4]int{f.Col - half, f.Row - half, f.Size, f.Size}
}

var (
	clsOnce sync.Once
	cls     *pigo.Pigo
	clsErr  error
)

func loadCascade() error {
	clsOnce.Do(func() {
		data, err := os.ReadFile(getCfg().CascadePath)
		if err != nil {
			clsErr = err
			return
		}
		p := pigo.NewPigo()
		c, err := p.Unpack(data)
		if err != nil {
			clsErr = err
			return
		}
		cls = c
	})
	return clsErr
}

// FaceAvailable 人脸检测能力是否可用
func FaceAvailable() bool {
	return loadCascade() == nil
}

// faceAvailable 内部使用（ai.go Init 调用）
func faceAvailable() bool { return FaceAvailable() }

// DetectFaces 检测人脸，按框尺寸从大到小返回。坐标换算回原图比例。
func DetectFaces(img image.Image) []Face {
	if loadCascade() != nil {
		return nil
	}
	b := img.Bounds()
	scale := 1.0
	work := img
	maxSide := b.Dx()
	if b.Dy() > maxSide {
		maxSide = b.Dy()
	}
	if maxSide > 640 {
		scale = 640.0 / float64(maxSide)
		work = imaging.Resize(img, int(float64(b.Dx())*scale+0.5), 0, imaging.Linear)
	}
	wb := work.Bounds()
	w, h := wb.Dx(), wb.Dy()
	// 转 NRGBA 后用 pigo 官方灰度转换（与级联训练数据分布一致，检出率更高）
	nrgba := imaging.Clone(work)
	pix := pigo.RgbToGrayscale(nrgba)
	params := pigo.ImageParams{Pixels: pix, Rows: h, Cols: w, Dim: w}

	var dets []pigo.Detection
	for _, angle := range []float64{-0.2, 0.0, 0.2} {
		d := cls.RunCascade(pigo.CascadeParams{
			MinSize:     w / 10,
			MaxSize:     w,
			ShiftFactor: 0.1,
			ScaleFactor: 1.1,
			ImageParams: params,
		}, angle)
		if len(d) > 0 {
			d = cls.ClusterDetections(d, 0.2)
			dets = append(dets, d...)
		}
	}
	if len(dets) == 0 {
		return nil
	}
	// 跨角度二次聚类，合并同一张脸的重复检出
	dets = cls.ClusterDetections(dets, 0.2)
	inv := 1.0 / scale
	faces := make([]Face, 0, len(dets))
	for _, d := range dets {
		if d.Q < 5.0 {
			continue
		}
		faces = append(faces, Face{
			Row:   int(float64(d.Row) * inv),
			Col:   int(float64(d.Col) * inv),
			Size:  int(float64(d.Scale) * inv),
			Score: d.Q,
		})
	}
	sort.Slice(faces, func(i, j int) bool { return faces[i].Size > faces[j].Size })
	return faces
}
