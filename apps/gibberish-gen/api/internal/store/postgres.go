package store

import (
	"errors"
	"strings"
	"time"

	"github.com/lumen/superapp-gibberish-gen/internal/model"
	"gorm.io/gorm"
)

type Postgres struct {
	db    *gorm.DB
	appID string
}

func NewPostgres(db *gorm.DB, appID string) *Postgres {
	if appID == "" {
		appID = "gibberish-gen"
	}
	return &Postgres{db: db, appID: appID}
}

func (p *Postgres) AutoMigrate() error {
	if err := p.db.AutoMigrate(&model.Category{}, &model.Template{}, &model.Record{}); err != nil {
		return err
	}
	for _, c := range defaultCategories(p.appID) {
		var exist model.Category
		err := p.db.Where("id = ? AND app_id = ?", c.ID, p.appID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := p.db.Create(&c).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	for _, t := range defaultTemplates(p.appID) {
		var exist model.Template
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

func (p *Postgres) ListCategories(kind string) []model.Category {
	var list []model.Category
	q := p.db.Where("app_id = ? AND status = 1", p.appID)
	if kind != "" {
		q = q.Where("kind = ?", kind)
	}
	q.Order("sort, id").Find(&list)
	return list
}

func (p *Postgres) GetCategory(id string) (model.Category, bool) {
	var c model.Category
	if err := p.db.Where("id = ? AND app_id = ?", id, p.appID).First(&c).Error; err != nil {
		return model.Category{}, false
	}
	return c, true
}

func (p *Postgres) ListTemplates(categoryID string) []model.Template {
	var list []model.Template
	q := p.db.Where("app_id = ? AND status = 1", p.appID)
	if categoryID != "" {
		q = q.Where("category_id = ?", categoryID)
	}
	q.Order("sort, id").Find(&list)
	return list
}

func (p *Postgres) Generate(guestID, categoryID, topic string) (model.Record, error) {
	cat, ok := p.GetCategory(categoryID)
	if !ok || cat.Status != 1 {
		return model.Record{}, errString("分类不存在")
	}
	tpls := p.ListTemplates(cat.ID)
	if len(tpls) == 0 {
		return model.Record{}, errString("暂无模板")
	}
	rec := model.Record{
		ID: newID("rec"), AppID: p.appID, GuestID: guestID,
		CategoryID: cat.ID, CategoryName: cat.Name, Topic: strings.TrimSpace(topic),
		Result: generateText(cat, tpls, topic), CreatedAt: time.Now(),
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

type errString string

func (e errString) Error() string { return string(e) }
