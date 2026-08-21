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

func (p *Postgres) Generate(guestID string, userID int64, categoryID, topic string) (model.Record, error) {
	cat, ok := p.GetCategory(categoryID)
	if !ok || cat.Status != 1 {
		return model.Record{}, errString("分类不存在")
	}
	tpls := p.ListTemplates(cat.ID)
	if len(tpls) == 0 {
		return model.Record{}, errString("暂无模板")
	}
	rec := model.Record{
		ID: newID("rec"), AppID: p.appID, GuestID: guestID, UserID: userID,
		CategoryID: cat.ID, CategoryName: cat.Name, Topic: strings.TrimSpace(topic),
		Result: generateText(cat, tpls, topic), CreatedAt: time.Now(),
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

// BindGuest 登录成功后把该游客的存量记录绑定到账号：
// UPDATE records SET user_id=? WHERE app_id=? AND guest_id=? AND (user_id IS NULL OR user_id=0)
// 末尾的条件保证只绑还没归属的游客数据，不抢别的账号已绑定的记录。
func (p *Postgres) BindGuest(guestID string, userID int64) error {
	if guestID == "" || userID <= 0 {
		return nil
	}
	return p.db.Model(&model.Record{}).
		Where("app_id = ? AND guest_id = ? AND (user_id IS NULL OR user_id = 0)", p.appID, guestID).
		Update("user_id", userID).Error
}

type errString string

func (e errString) Error() string { return string(e) }
