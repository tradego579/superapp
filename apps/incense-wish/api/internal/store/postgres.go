package store

import (
	"errors"
	"time"

	"github.com/lumen/superapp-incense-wish/internal/model"
	"gorm.io/gorm"
)

type Postgres struct {
	db    *gorm.DB
	appID string
}

func NewPostgres(db *gorm.DB, appID string) *Postgres {
	if appID == "" {
		appID = "incense-wish"
	}
	return &Postgres{db: db, appID: appID}
}

func (p *Postgres) AutoMigrate() error {
	if err := p.db.AutoMigrate(&model.IncenseType{}, &model.Wish{}, &model.BurnSession{}); err != nil {
		return err
	}
	return p.seedTypes()
}

func (p *Postgres) seedTypes() error {
	seeds := []model.IncenseType{
		{ID: "zhu-xiang", AppID: p.appID, Name: "上柱香", Emoji: "🕯️", DurationSec: 180, Blessing: "一柱清香，心想事成", Scene: "wish", Status: 1},
		{ID: "ping-an", AppID: p.appID, Name: "平安香", Emoji: "🪔", DurationSec: 240, Blessing: "出入平安，诸事顺遂", Scene: "wish", Status: 1},
		{ID: "si-nian", AppID: p.appID, Name: "思念烛", Emoji: "✨", DurationSec: 300, Blessing: "愿你被世界温柔以待", Scene: "memorial", Status: 1},
		{ID: "jing-xin", AppID: p.appID, Name: "静心香", Emoji: "🧘", DurationSec: 600, Blessing: "心无旁骛，专注当下", Scene: "focus", Status: 1},
		{ID: "gan-en", AppID: p.appID, Name: "感恩香", Emoji: "🙏", DurationSec: 180, Blessing: "知足常乐，感恩遇见", Scene: "gratitude", Status: 1},
	}
	for _, t := range seeds {
		var exist model.IncenseType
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

func (p *Postgres) ListTypes() []model.IncenseType {
	var list []model.IncenseType
	p.db.Where("app_id = ? AND status = 1", p.appID).Order("id").Find(&list)
	return list
}

func (p *Postgres) FindType(id string) (model.IncenseType, bool) {
	var t model.IncenseType
	err := p.db.Where("id = ? AND app_id = ?", id, p.appID).First(&t).Error
	if err != nil {
		return model.IncenseType{}, false
	}
	return t, true
}

func (p *Postgres) CreateWish(guestID string, userID int64, incenseID, content, scene string) (model.Wish, error) {
	t, ok := p.FindType(incenseID)
	if !ok {
		return model.Wish{}, ErrNotFound
	}
	if scene == "" {
		scene = t.Scene
	}
	w := model.Wish{
		ID:          newID("wish"),
		AppID:       p.appID,
		GuestID:     guestID,
		UserID:      userID,
		IncenseID:   t.ID,
		IncenseName: t.Name,
		Content:     content,
		Scene:       scene,
		CreatedAt:   time.Now(),
	}
	if err := p.db.Create(&w).Error; err != nil {
		return model.Wish{}, err
	}
	return w, nil
}

func (p *Postgres) ListWishes(guestID string, userID int64, limit int) []model.Wish {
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
	var list []model.Wish
	q.Order("created_at desc").Limit(limit).Find(&list)
	return list
}

func (p *Postgres) StartBurn(guestID string, userID int64, incenseID, wishID string) (model.BurnSession, error) {
	t, ok := p.FindType(incenseID)
	if !ok {
		return model.BurnSession{}, ErrNotFound
	}
	now := time.Now()
	s := model.BurnSession{
		ID:          newID("burn"),
		AppID:       p.appID,
		GuestID:     guestID,
		UserID:      userID,
		WishID:      wishID,
		IncenseID:   t.ID,
		IncenseName: t.Name,
		DurationSec: t.DurationSec,
		StartedAt:   now,
		EndsAt:      now.Add(time.Duration(t.DurationSec) * time.Second),
		Status:      "burning",
		Progress:    0,
	}
	if err := p.db.Create(&s).Error; err != nil {
		return model.BurnSession{}, err
	}
	return s, nil
}

func (p *Postgres) GetSession(id string) (model.BurnSession, bool) {
	var s model.BurnSession
	if err := p.db.Where("id = ? AND app_id = ?", id, p.appID).First(&s).Error; err != nil {
		return model.BurnSession{}, false
	}
	fillProgress(&s)
	if s.Status == "done" {
		_ = p.db.Model(&model.BurnSession{}).Where("id = ?", s.ID).Update("status", "done")
	}
	return s, true
}

// BindGuest 登录成功后把该游客的存量记录绑定到账号：
// UPDATE ... SET user_id=? WHERE app_id=? AND guest_id=? AND (user_id IS NULL OR user_id=0)
// 末尾的条件保证只绑还没归属的游客数据，不抢别的账号已绑定的记录。
func (p *Postgres) BindGuest(guestID string, userID int64) error {
	if guestID == "" || userID <= 0 {
		return nil
	}
	where := "app_id = ? AND guest_id = ? AND (user_id IS NULL OR user_id = 0)"
	if err := p.db.Model(&model.Wish{}).Where(where, p.appID, guestID).Update("user_id", userID).Error; err != nil {
		return err
	}
	return p.db.Model(&model.BurnSession{}).Where(where, p.appID, guestID).Update("user_id", userID).Error
}

func fillProgress(s *model.BurnSession) {
	now := time.Now()
	if now.After(s.EndsAt) {
		s.Status = "done"
		s.Progress = 1
		return
	}
	elapsed := now.Sub(s.StartedAt).Seconds()
	s.Progress = elapsed / float64(s.DurationSec)
	if s.Progress < 0 {
		s.Progress = 0
	}
	if s.Progress > 1 {
		s.Progress = 1
	}
	s.Status = "burning"
}
