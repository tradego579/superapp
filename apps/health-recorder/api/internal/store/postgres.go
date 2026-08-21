package store

import (
	"errors"
	"time"

	"github.com/lumen/superapp-health-recorder/internal/model"
	"gorm.io/gorm"
)

type Postgres struct {
	db    *gorm.DB
	appID string
}

func NewPostgres(db *gorm.DB, appID string) *Postgres {
	if appID == "" {
		appID = "health-recorder"
	}
	return &Postgres{db: db, appID: appID}
}

func (p *Postgres) AutoMigrate() error {
	if err := p.db.AutoMigrate(&model.MetricType{}, &model.Scan{}); err != nil {
		return err
	}
	return p.seedMetrics()
}

func (p *Postgres) seedMetrics() error {
	for _, t := range defaultMetrics(p.appID) {
		var exist model.MetricType
		err := p.db.Where("id = ? AND app_id = ?", t.ID, p.appID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := p.db.Create(&t).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) ListMetrics() []model.MetricType {
	var list []model.MetricType
	p.db.Where("app_id = ? AND status = 1", p.appID).Order("sort, id").Find(&list)
	return list
}

func (p *Postgres) StartScan(guestID string, userID int64) (model.Scan, error) {
	now := time.Now()
	s := model.Scan{
		ID:          newID("scan"),
		AppID:       p.appID,
		GuestID:     guestID,
		UserID:      userID,
		DurationSec: ScanDurationSec,
		Status:      "scanning",
		StartedAt:   now,
		EndedAt:     now.Add(ScanDurationSec * time.Second),
	}
	if err := p.db.Create(&s).Error; err != nil {
		return model.Scan{}, err
	}
	return s, nil
}

func (p *Postgres) GetScan(id string, userID int64) (model.Scan, bool) {
	var s model.Scan
	q := p.db.Where("id = ? AND app_id = ?", id, p.appID)
	// 登录用户只能看归属自己的记录；游客维持原行为（只按 id 查）
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	}
	if err := q.First(&s).Error; err != nil {
		return model.Scan{}, false
	}
	before := s.Status
	fillScanProgress(&s)
	if s.Status == "done" && before != "done" {
		_ = p.db.Model(&model.Scan{}).Where("id = ?", s.ID).Updates(map[string]interface{}{
			"status":     "done",
			"heart_rate": s.HeartRate,
			"systolic":   s.Systolic,
			"diastolic":  s.Diastolic,
			"glucose":    s.Glucose,
			"breath":     s.Breath,
			"hrv":        s.HRV,
			"stress":     s.Stress,
			"bmi":        s.BMI,
			"skin_age":   s.SkinAge,
			"report":     s.Report,
			"ended_at":   s.EndedAt,
		})
	}
	return s, true
}

func (p *Postgres) ListScans(guestID string, userID int64, limit int) []model.Scan {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	q := p.db.Where("app_id = ?", p.appID)
	// 已登录按 user_id 过滤；游客维持按 guest_id 过滤
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	} else if guestID != "" {
		q = q.Where("guest_id = ?", guestID)
	}
	var list []model.Scan
	q.Order("started_at desc").Limit(limit).Find(&list)
	for i := range list {
		fillScanProgress(&list[i])
	}
	return list
}

// BindGuest 登录成功后把该游客的存量记录绑定到账号：
// UPDATE scans SET user_id=? WHERE app_id=? AND guest_id=? AND (user_id IS NULL OR user_id=0)
// 末尾的条件保证只绑还没归属的游客数据，不抢别的账号已绑定的记录。
func (p *Postgres) BindGuest(guestID string, userID int64) error {
	if guestID == "" || userID <= 0 {
		return nil
	}
	return p.db.Model(&model.Scan{}).
		Where("app_id = ? AND guest_id = ? AND (user_id IS NULL OR user_id = 0)", p.appID, guestID).
		Update("user_id", userID).Error
}
