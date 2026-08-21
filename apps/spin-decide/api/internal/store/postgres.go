package store

import (
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/lumen/superapp-spin-decide/internal/model"
	"gorm.io/gorm"
)

type Postgres struct {
	db    *gorm.DB
	appID string
}

func NewPostgres(db *gorm.DB, appID string) *Postgres {
	if appID == "" {
		appID = "spin-decide"
	}
	return &Postgres{db: db, appID: appID}
}

func (p *Postgres) AutoMigrate() error {
	if err := p.db.AutoMigrate(&model.Wheel{}, &model.Record{}); err != nil {
		return err
	}
	for _, w := range defaultWheels(p.appID) {
		var exist model.Wheel
		err := p.db.Where("id = ? AND app_id = ?", w.ID, p.appID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := p.db.Create(&w).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) ListWheels(guestID string, userID int64) []model.Wheel {
	var list []model.Wheel
	// 内置盘大家都可见；自建盘：已登录按 user_id 过滤，游客维持按 guest_id 过滤
	if userID > 0 {
		p.db.Where("app_id = ? AND status = 1 AND (builtin = 1 OR user_id = ?)", p.appID, userID).
			Order("builtin desc, sort, id").Find(&list)
	} else {
		p.db.Where("app_id = ? AND status = 1 AND (builtin = 1 OR guest_id = ?)", p.appID, guestID).
			Order("builtin desc, sort, id").Find(&list)
	}
	return list
}

func (p *Postgres) GetWheel(id string) (model.Wheel, bool) {
	var w model.Wheel
	if err := p.db.Where("id = ? AND app_id = ?", id, p.appID).First(&w).Error; err != nil {
		return model.Wheel{}, false
	}
	return w, true
}

func (p *Postgres) SaveWheel(w model.Wheel) (model.Wheel, error) {
	w.AppID = p.appID
	if w.ID == "" {
		w.ID = newID("wheel")
	}
	if w.Status == 0 {
		w.Status = 1
	}
	if err := p.db.Save(&w).Error; err != nil {
		return model.Wheel{}, err
	}
	return w, nil
}

func (p *Postgres) Play(guestID string, userID int64, wheelID, tool string, extra map[string]interface{}) (model.Record, error) {
	tool = strings.TrimSpace(tool)
	if tool == "" {
		tool = "wheel"
	}
	var wheel model.Wheel
	if tool == "wheel" {
		ok := false
		wheel, ok = p.GetWheel(wheelID)
		if !ok {
			return model.Record{}, errString("转盘不存在")
		}
	}
	name, result := playResult(tool, wheel, extra)
	rec := model.Record{
		ID: newID("rec"), AppID: p.appID, GuestID: guestID, UserID: userID,
		WheelID: wheel.ID, WheelName: name, Tool: tool, Result: result, CreatedAt: time.Now(),
	}
	if err := p.db.Create(&rec).Error; err != nil {
		return model.Record{}, err
	}
	return rec, nil
}

func (p *Postgres) ListRecords(guestID string, userID int64, limit int) []model.Record {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	q := p.db.Where("app_id = ?", p.appID)
	// 已登录按 user_id 过滤；游客维持按 guest_id 过滤
	if userID > 0 {
		q = q.Where("user_id = ?", userID)
	} else {
		q = q.Where("guest_id = ?", guestID)
	}
	var list []model.Record
	q.Order("created_at desc").Limit(limit).Find(&list)
	return list
}

// BindGuest 登录成功后把该游客的存量数据绑定到账号：
// UPDATE ... SET user_id=? WHERE app_id=? AND guest_id=? AND (user_id IS NULL OR user_id=0)
// 末尾的条件保证只绑还没归属的游客数据，不抢别的账号已绑定的记录。
func (p *Postgres) BindGuest(guestID string, userID int64) error {
	if guestID == "" || userID <= 0 {
		return nil
	}
	where := "app_id = ? AND guest_id = ? AND (user_id IS NULL OR user_id = 0)"
	if err := p.db.Model(&model.Wheel{}).Where(where, p.appID, guestID).Update("user_id", userID).Error; err != nil {
		return err
	}
	return p.db.Model(&model.Record{}).Where(where, p.appID, guestID).Update("user_id", userID).Error
}

func EncodeItems(items []string) string {
	b, _ := json.Marshal(items)
	return string(b)
}
