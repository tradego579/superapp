package ai

import (
	"image"

	"github.com/disintegration/imaging"
)

// QualityResult 照片质量检测结果
type QualityResult struct {
	Pass       bool     `json:"pass"`
	Reasons    []string `json:"reasons"`
	Brightness float64  `json:"brightness"`
	Sharpness  float64  `json:"sharpness"`
	FaceCount  int      `json:"face_count"`
}

// Quality 评估照片：亮度 / 清晰度（拉普拉斯方差）/ 人脸数量
func Quality(img image.Image, faces []Face) QualityResult {
	res := QualityResult{Pass: true, Reasons: []string{}}
	gray := imaging.Grayscale(img)
	b := gray.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		res.Pass = false
		res.Reasons = append(res.Reasons, "图片无效")
		return res
	}

	// 平均亮度
	var sum float64
	n := w * h
	for y := 0; y < h; y++ {
		row := y * gray.Stride
		for x := 0; x < w; x++ {
			sum += float64(gray.Pix[row+x])
		}
	}
	res.Brightness = sum / float64(n)
	if res.Brightness < 50 {
		res.Pass = false
		res.Reasons = append(res.Reasons, "照片太暗，请在光线充足处拍摄")
	} else if res.Brightness > 220 {
		res.Pass = false
		res.Reasons = append(res.Reasons, "照片过曝，请避开强光")
	}

	// 拉普拉斯方差（4 邻域卷积）
	if w >= 3 && h >= 3 {
		var s1, s2 float64
		var cnt int
		for y := 1; y < h-1; y++ {
			for x := 1; x < w-1; x++ {
				c := float64(gray.Pix[y*gray.Stride+x]) * 4
				lap := c -
					float64(gray.Pix[y*gray.Stride+x-1]) -
					float64(gray.Pix[y*gray.Stride+x+1]) -
					float64(gray.Pix[(y-1)*gray.Stride+x]) -
					float64(gray.Pix[(y+1)*gray.Stride+x])
				s1 += lap
				s2 += lap * lap
				cnt++
			}
		}
		mean := s1 / float64(cnt)
		res.Sharpness = s2/float64(cnt) - mean*mean
	}
	if res.Sharpness < 60 {
		res.Pass = false
		res.Reasons = append(res.Reasons, "照片模糊，请持稳手机重新拍摄")
	}

	res.FaceCount = len(faces)
	if len(faces) == 0 {
		res.Pass = false
		res.Reasons = append(res.Reasons, "未检测到人脸，请正对镜头")
	} else if len(faces) > 1 {
		res.Pass = false
		res.Reasons = append(res.Reasons, "检测到多个人脸，请确保画面中只有一人")
	}
	return res
}
