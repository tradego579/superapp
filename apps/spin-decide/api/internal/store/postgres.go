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

func (p *Postgres) ListWheels(guestID string) []model.Wheel {
	var list []model.Wheel
	p.db.Where("app_id = ? AND status = 1 AND (builtin = 1 OR guest_id = ?)", p.appID, guestID).
		Order("builtin desc, sort, id").Find(&list)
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

func (p *Postgres) Play(guestID, wheelID, tool string, extra map[string]interface{}) (model.Record, error) {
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
		ID: newID("rec"), AppID: p.appID, GuestID: guestID,
		WheelID: wheel.ID, WheelName: name, Tool: tool, Result: result, CreatedAt: time.Now(),
	}
	if err := p.db.Create(&rec).Error; err != nil {
		return model.Record{}, err
	}
	return rec, nil
}

func (p *Postgres) ListRecords(guestID string, limit int) []model.Record {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	var list []model.Record
	p.db.Where("app_id = ? AND guest_id = ?", p.appID, guestID).Order("created_at desc").Limit(limit).Find(&list)
	return list
}

func EncodeItems(items []string) string {
	b, _ := json.Marshal(items)
	return string(b)
}
