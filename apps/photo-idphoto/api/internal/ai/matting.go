package ai

import (
	"errors"
	"image"
	"image/color"
	"log"
	"os"
	"sync"

	"github.com/disintegration/imaging"
	ort "github.com/yalue/onnxruntime_go"
)

const (
	modelSide = 320
)

var (
	errAIUnavailable = errors.New("ai matting unavailable")

	sessOnce   sync.Once
	sess       *ort.AdvancedSession
	sessErr    error
	inTensor   *ort.Tensor[float32]
	outTensor  *ort.Tensor[float32]
	outW, outH int
	runMu      sync.Mutex
)

// Available 抠图能力是否可用（onnxruntime 环境 + 模型文件）
func Available() bool {
	initEnv()
	if !envOK {
		return false
	}
	if _, err := os.Stat(getCfg().ModelPath); err != nil {
		return false
	}
	return true
}

// loadSession 懒加载推理 session（仅调用一次，线程安全）
func loadSession() error {
	sessOnce.Do(func() {
		defer func() {
			if r := recover(); r != nil {
				sessErr = errAIUnavailable
				log.Printf("[ai] session init panic: %v", r)
			}
		}()
		if !envOK {
			sessErr = errAIUnavailable
			return
		}
		path := getCfg().ModelPath
		if _, err := os.Stat(path); err != nil {
			sessErr = errAIUnavailable
			log.Printf("[ai] model not found: %s", path)
			return
		}
		ins, outs, err := ort.GetInputOutputInfo(path)
		if err != nil || len(ins) == 0 || len(outs) == 0 {
			sessErr = errAIUnavailable
			log.Printf("[ai] model io info: %v", err)
			return
		}
		outW, outH = modelSide, modelSide
		oshape := outs[0].Dimensions
		if len(oshape) == 4 && oshape[2] > 0 && oshape[3] > 0 {
			outH, outW = int(oshape[2]), int(oshape[3])
		}
		in, err := ort.NewEmptyTensor[float32](ort.NewShape(1, 3, modelSide, modelSide))
		if err != nil {
			sessErr = err
			return
		}
		out, err := ort.NewEmptyTensor[float32](ort.NewShape(1, 1, int64(outH), int64(outW)))
		if err != nil {
			sessErr = err
			return
		}
		opts, err := ort.NewSessionOptions()
		if err != nil {
			sessErr = err
			return
		}
		_ = opts.SetIntraOpNumThreads(2)
		defer opts.Destroy()

		s, err := ort.NewAdvancedSession(path,
			[]string{ins[0].Name}, []string{outs[0].Name},
			[]ort.ArbitraryTensor{in}, []ort.ArbitraryTensor{out}, opts)
		if err != nil {
			sessErr = err
			return
		}
		inTensor, outTensor, sess = in, out, s
	})
	return sessErr
}

// blurGray 对灰度图做高斯模糊（imaging.Blur 返回 NRGBA，转换回 Gray）
func blurGray(g *image.Gray, radius float64) *image.Gray {
	n := imaging.Blur(g, radius)
	out := image.NewGray(g.Bounds())
	for y := 0; y < g.Bounds().Dy(); y++ {
		for x := 0; x < g.Bounds().Dx(); x++ {
			r, _, _, _ := n.At(x, y).RGBA()
			out.Pix[y*out.Stride+x] = uint8(r >> 8)
		}
	}
	return out
}

// Matte 对图片做人像分割，返回与原图同尺寸的 alpha 灰度图（0~255）。
// 内部串行执行（session 不可并发）。
func Matte(src image.Image) (*image.Gray, error) {
	if !Available() {
		return nil, errAIUnavailable
	}
	if err := loadSession(); err != nil {
		return nil, err
	}

	small := imaging.Resize(src, modelSide, modelSide, imaging.Linear)
	data := inTensor.GetData()
	// NCHW + ImageNet mean/std 归一化
	mean := [3]float32{0.485, 0.456, 0.406}
	std := [3]float32{0.229, 0.224, 0.225}
	n := modelSide * modelSide
	for y := 0; y < modelSide; y++ {
		for x := 0; x < modelSide; x++ {
			r, g, b, _ := small.At(x, y).RGBA()
			i := y*modelSide + x
			data[i] = (float32(r>>8)/255.0 - mean[0]) / std[0]
			data[n+i] = (float32(g>>8)/255.0 - mean[1]) / std[1]
			data[2*n+i] = (float32(b>>8)/255.0 - mean[2]) / std[2]
		}
	}

	runMu.Lock()
	err := sess.Run()
	runMu.Unlock()
	if err != nil {
		return nil, err
	}

	out := outTensor.GetData()
	// min-max 归一化到 0~255
	mn, mx := float32(1e30), float32(-1e30)
	for _, v := range out {
		if v < mn {
			mn = v
		}
		if v > mx {
			mx = v
		}
	}
	span := mx - mn
	if span < 1e-6 {
		span = 1e-6
	}
	mask := image.NewGray(image.Rect(0, 0, outW, outH))
	for y := 0; y < outH; y++ {
		for x := 0; x < outW; x++ {
			v := (out[y*outW+x] - mn) / span
			mask.SetGray(x, y, color.Gray{Y: uint8(v*255 + 0.5)})
		}
	}
	b := src.Bounds()
	resized := imaging.Resize(mask, b.Dx(), b.Dy(), imaging.Linear)
	out2 := image.NewGray(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			r, _, _, _ := resized.At(x, y).RGBA()
			out2.Pix[y*out2.Stride+x] = uint8(r >> 8)
		}
	}
	return out2, nil
}
