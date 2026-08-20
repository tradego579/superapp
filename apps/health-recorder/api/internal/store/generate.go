package store

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/lumen/superapp-health-recorder/internal/model"
)

func defaultMetrics(appID string) []model.MetricType {
	return []model.MetricType{
		{ID: "heart-rate", AppID: appID, Name: "心率", Unit: "bpm", Emoji: "❤️", Hint: "静息心率参考", Sort: 1, Status: 1},
		{ID: "blood-pressure", AppID: appID, Name: "血压", Unit: "mmHg", Emoji: "🩸", Hint: "收缩压 / 舒张压", Sort: 2, Status: 1},
		{ID: "glucose", AppID: appID, Name: "血糖趋势", Unit: "mmol/L", Emoji: "🍬", Hint: "餐间参考趋势", Sort: 3, Status: 1},
		{ID: "breath", AppID: appID, Name: "呼吸", Unit: "次/分", Emoji: "🌬️", Hint: "呼吸频率", Sort: 4, Status: 1},
		{ID: "hrv", AppID: appID, Name: "HRV", Unit: "ms", Emoji: "📈", Hint: "心率变异性", Sort: 5, Status: 1},
		{ID: "stress", AppID: appID, Name: "心理压力", Unit: "", Emoji: "🧘", Hint: "0-100 指数", Sort: 6, Status: 1},
		{ID: "bmi", AppID: appID, Name: "BMI", Unit: "", Emoji: "⚖️", Hint: "体质指数趋势", Sort: 7, Status: 1},
		{ID: "skin-age", AppID: appID, Name: "皮肤年龄", Unit: "岁", Emoji: "✨", Hint: "肤质参考", Sort: 8, Status: 1},
	}
}

func fillScanProgress(s *model.Scan) {
	now := time.Now()
	if s.Status == "done" && s.HeartRate > 0 {
		s.Progress = 1
		return
	}
	elapsed := now.Sub(s.StartedAt).Seconds()
	dur := float64(s.DurationSec)
	if dur <= 0 {
		dur = ScanDurationSec
	}
	if elapsed >= dur {
		if s.HeartRate == 0 {
			applyGenerated(s)
		}
		s.Status = "done"
		s.Progress = 1
		if s.EndedAt.IsZero() {
			s.EndedAt = s.StartedAt.Add(time.Duration(dur) * time.Second)
		}
		return
	}
	s.Status = "scanning"
	s.Progress = elapsed / dur
	if s.Progress < 0 {
		s.Progress = 0
	}
}

func applyGenerated(s *model.Scan) {
	r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(len(s.GuestID))))
	s.HeartRate = 62 + r.Intn(18)
	s.Systolic = 108 + r.Intn(16)
	s.Diastolic = 68 + r.Intn(12)
	s.Glucose = 4.6 + r.Float64()*1.4
	s.Glucose = float64(int(s.Glucose*10)) / 10
	s.Breath = 14 + r.Intn(6)
	s.HRV = 38 + r.Intn(28)
	s.Stress = 22 + r.Intn(28)
	s.BMI = 20.4 + r.Float64()*4.2
	s.BMI = float64(int(s.BMI*10)) / 10
	s.SkinAge = 24 + r.Intn(12)
	s.Report = buildReport(s)
}

func buildReport(s *model.Scan) string {
	hr := "心率处于常见静息区间"
	if s.HeartRate >= 80 {
		hr = "心率略偏快，可留意休息与补水"
	}
	bp := "血压读数落在常见参考范围"
	if s.Systolic >= 130 {
		bp = "收缩压略偏高，建议规律作息后再测"
	}
	st := "心理压力指数适中"
	if s.Stress >= 45 {
		st = "压力指数偏高，可尝试深呼吸放松"
	}
	return fmt.Sprintf("本次扫脸评估：%s；%s；%s。结果仅供日常参考，不能替代医疗诊断。", hr, bp, st)
}
