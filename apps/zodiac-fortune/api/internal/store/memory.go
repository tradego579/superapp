package store

import (
	"encoding/json"
	"sort"
	"sync"
	"time"

	"github.com/lumen/superapp-zodiac-fortune/internal/model"
)

type Memory struct {
	mu       sync.Mutex
	signs    map[string]model.Sign
	rankings []model.Ranking
	quizzes  map[string]model.Quiz
	records  []model.Record
	appID    string
}

func NewMemory() *Memory {
	m := &Memory{
		signs:    map[string]model.Sign{},
		quizzes:  map[string]model.Quiz{},
		appID:    "zodiac-fortune",
		rankings: defaultRankings("zodiac-fortune"),
	}
	for _, s := range defaultSigns(m.appID) {
		m.signs[s.ID] = s
	}
	for _, q := range defaultQuizzes(m.appID) {
		m.quizzes[q.ID] = q
	}
	return m
}

func (m *Memory) ListSigns() []model.Sign {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Sign, 0, len(m.signs))
	for _, s := range m.signs {
		if s.Status == 1 {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out
}

func (m *Memory) GetSign(id string) (model.Sign, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.signs[id]
	return s, ok
}

func (m *Memory) Fortune(signID, date string) (map[string]interface{}, error) {
	s, ok := m.GetSign(signID)
	if !ok || s.Status != 1 {
		return nil, errString("星座不存在")
	}
	return buildFortune(s, date), nil
}

func (m *Memory) Match(signA, signB string) (map[string]interface{}, error) {
	a, ok := m.GetSign(signA)
	if !ok {
		return nil, errString("请选择双方星座")
	}
	b, ok := m.GetSign(signB)
	if !ok {
		return nil, errString("请选择双方星座")
	}
	return buildMatch(a, b), nil
}

func (m *Memory) ListRankings() []map[string]interface{} {
	m.mu.Lock()
	defer m.mu.Unlock()
	return rankingMaps(m.rankings)
}

func (m *Memory) ListQuizzes() []model.Quiz {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Quiz, 0, len(m.quizzes))
	for _, q := range m.quizzes {
		if q.Status == 1 {
			out = append(out, q)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out
}

func (m *Memory) GetQuiz(id string) (model.Quiz, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	q, ok := m.quizzes[id]
	return q, ok
}

func (m *Memory) SubmitQuiz(guestID string, userID int64, quizID string, answers []int) (model.Record, map[string]interface{}, error) {
	q, ok := m.GetQuiz(quizID)
	if !ok || q.Status != 1 {
		return model.Record{}, nil, errString("测试不存在")
	}
	total, picked, err := scoreQuiz(q, answers)
	if err != nil {
		return model.Record{}, nil, err
	}
	payload, _ := json.Marshal(map[string]interface{}{"answers": answers, "score": total})
	rec := model.Record{
		ID: newID("rec"), AppID: m.appID, GuestID: guestID, UserID: userID, Kind: "quiz",
		Title: q.Name + " · " + picked.Title, Result: picked.Body, Payload: string(payload),
		CreatedAt: time.Now(),
	}
	m.mu.Lock()
	m.records = append([]model.Record{rec}, m.records...)
	m.mu.Unlock()
	data := map[string]interface{}{
		"quizId": q.ID, "quizName": q.Name, "score": total,
		"title": picked.Title, "body": picked.Body, "recordId": rec.ID,
	}
	return rec, data, nil
}

func (m *Memory) Combo(signID, animalID, blood string) (map[string]interface{}, error) {
	s, ok := m.GetSign(signID)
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

func (m *Memory) ListAnimals() []Animal   { return defaultAnimals() }
func (m *Memory) ListBloods() []BloodType { return defaultBloods() }

func (m *Memory) SaveRecord(rec model.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rec.ID == "" {
		rec.ID = newID("rec")
	}
	if rec.AppID == "" {
		rec.AppID = m.appID
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	m.records = append([]model.Record{rec}, m.records...)
	return nil
}

func (m *Memory) ListRecords(guestID string, userID int64, limit int) []model.Record {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Record, 0)
	for _, r := range m.records {
		// 已登录按 user_id 过滤；游客维持按 guest_id 过滤
		if userID > 0 {
			if r.UserID != userID {
				continue
			}
		} else if r.GuestID != guestID {
			continue
		}
		out = append(out, r)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (m *Memory) BindGuest(guestID string, userID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if guestID == "" || userID <= 0 {
		return nil
	}
	for i := range m.records {
		// 只绑还没归属的游客数据，不抢别的账号已绑定的记录
		if m.records[i].GuestID == guestID && m.records[i].UserID == 0 {
			m.records[i].UserID = userID
		}
	}
	return nil
}
