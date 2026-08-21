package store

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/lumen/superapp-zodiac-fortune/internal/model"
	"gorm.io/gorm"
)

type Postgres struct {
	db    *gorm.DB
	appID string
}

func NewPostgres(db *gorm.DB, appID string) *Postgres {
	if appID == "" {
		appID = "zodiac-fortune"
	}
	return &Postgres{db: db, appID: appID}
}

func (p *Postgres) AutoMigrate() error {
	if err := p.db.AutoMigrate(&model.Sign{}, &model.Ranking{}, &model.Quiz{}, &model.Record{}); err != nil {
		return err
	}
	for _, s := range defaultSigns(p.appID) {
		var exist model.Sign
		err := p.db.Where("id = ? AND app_id = ?", s.ID, p.appID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := p.db.Create(&s).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	for _, r := range defaultRankings(p.appID) {
		var exist model.Ranking
		err := p.db.Where("id = ? AND app_id = ?", r.ID, p.appID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := p.db.Create(&r).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	for _, q := range defaultQuizzes(p.appID) {
		var exist model.Quiz
		err := p.db.Where("id = ? AND app_id = ?", q.ID, p.appID).First(&exist).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			if err := p.db.Create(&q).Error; err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	return nil
}

func (p *Postgres) ListSigns() []model.Sign {
	var list []model.Sign
	p.db.Where("app_id = ? AND status = 1", p.appID).Order("sort, id").Find(&list)
	return list
}

func (p *Postgres) GetSign(id string) (model.Sign, bool) {
	var s model.Sign
	if err := p.db.Where("id = ? AND app_id = ?", id, p.appID).First(&s).Error; err != nil {
		return model.Sign{}, false
	}
	return s, true
}

func (p *Postgres) Fortune(signID, date string) (map[string]interface{}, error) {
	s, ok := p.GetSign(signID)
	if !ok || s.Status != 1 {
		return nil, errString("星座不存在")
	}
	return buildFortune(s, date), nil
}

func (p *Postgres) Match(signA, signB string) (map[string]interface{}, error) {
	a, ok := p.GetSign(signA)
	if !ok {
		return nil, errString("请选择双方星座")
	}
	b, ok := p.GetSign(signB)
	if !ok {
		return nil, errString("请选择双方星座")
	}
	return buildMatch(a, b), nil
}

func (p *Postgres) ListRankings() []map[string]interface{} {
	var list []model.Ranking
	p.db.Where("app_id = ? AND status = 1", p.appID).Order("sort, id").Find(&list)
	return rankingMaps(list)
}

func (p *Postgres) ListQuizzes() []model.Quiz {
	var list []model.Quiz
	p.db.Where("app_id = ? AND status = 1", p.appID).Order("sort, id").Find(&list)
	return list
}

func (p *Postgres) GetQuiz(id string) (model.Quiz, bool) {
	var q model.Quiz
	if err := p.db.Where("id = ? AND app_id = ?", id, p.appID).First(&q).Error; err != nil {
		return model.Quiz{}, false
	}
	return q, true
}

func (p *Postgres) SubmitQuiz(guestID string, userID int64, quizID string, answers []int) (model.Record, map[string]interface{}, error) {
	q, ok := p.GetQuiz(quizID)
	if !ok || q.Status != 1 {
		return model.Record{}, nil, errString("测试不存在")
	}
	total, picked, err := scoreQuiz(q, answers)
	if err != nil {
		return model.Record{}, nil, err
	}
	payload, _ := json.Marshal(map[string]interface{}{"answers": answers, "score": total})
	rec := model.Record{
		ID: newID("rec"), AppID: p.appID, GuestID: guestID, UserID: userID, Kind: "quiz",
		Title: q.Name + " · " + picked.Title, Result: picked.Body, Payload: string(payload),
		CreatedAt: time.Now(),
	}
	if err := p.db.Create(&rec).Error; err != nil {
		return model.Record{}, nil, err
	}
	data := map[string]interface{}{
		"quizId": q.ID, "quizName": q.Name, "score": total,
		"title": picked.Title, "body": picked.Body, "recordId": rec.ID,
	}
	return rec, data, nil
}

func (p *Postgres) Combo(signID, animalID, blood string) (map[string]interface{}, error) {
	s, ok := p.GetSign(signID)
	if !ok {
		return nil, errString("请选择星座")
	}
	a, ok := findAnimal(animalID)
	if !ok {
		return nil, errString("请选择生肖")
	}
	b, ok := findBlood(blood)
	if !ok {
		return nil, errString("请选择血型")
	}
	return buildCombo(s, a, b), nil
}

func (p *Postgres) ListAnimals() []Animal { return defaultAnimals() }
func (p *Postgres) ListBloods() []BloodType { return defaultBloods() }

func (p *Postgres) SaveRecord(rec model.Record) error {
	if rec.ID == "" {
		rec.ID = newID("rec")
	}
	if rec.AppID == "" {
		rec.AppID = p.appID
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	return p.db.Create(&rec).Error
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
