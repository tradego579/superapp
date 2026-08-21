package store

import (
	"sync"
	"time"

	"github.com/lumen/superapp-incense-wish/internal/model"
)

// Memory 进程内存储，方便第二个 App 先跑通联调；接库时把接口换掉即可。
type Memory struct {
	mu       sync.RWMutex
	types    []model.IncenseType
	wishes   []model.Wish
	sessions map[string]*model.BurnSession
}

func NewMemory() *Memory {
	return &Memory{
		types: []model.IncenseType{
			{ID: "zhu-xiang", Name: "上柱香", Emoji: "🕯️", DurationSec: 180, Blessing: "一柱清香，心想事成", Scene: "wish"},
			{ID: "ping-an", Name: "平安香", Emoji: "🪔", DurationSec: 240, Blessing: "出入平安，诸事顺遂", Scene: "wish"},
			{ID: "si-nian", Name: "思念烛", Emoji: "✨", DurationSec: 300, Blessing: "愿你被世界温柔以待", Scene: "memorial"},
			{ID: "jing-xin", Name: "静心香", Emoji: "🧘", DurationSec: 600, Blessing: "心无旁骛，专注当下", Scene: "focus"},
			{ID: "gan-en", Name: "感恩香", Emoji: "🙏", DurationSec: 180, Blessing: "知足常乐，感恩遇见", Scene: "gratitude"},
		},
		wishes:   make([]model.Wish, 0, 64),
		sessions: make(map[string]*model.BurnSession),
	}
}

func (m *Memory) ListTypes() []model.IncenseType {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.IncenseType, len(m.types))
	copy(out, m.types)
	return out
}

func (m *Memory) FindType(id string) (model.IncenseType, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, t := range m.types {
		if t.ID == id {
			return t, true
		}
	}
	return model.IncenseType{}, false
}

func (m *Memory) CreateWish(guestID string, userID int64, incenseID, content, scene string) (model.Wish, error) {
	t, ok := m.FindType(incenseID)
	if !ok {
		return model.Wish{}, ErrNotFound
	}
	if scene == "" {
		scene = t.Scene
	}
	w := model.Wish{
		ID:          newID("wish"),
		AppID:       "incense-wish",
		GuestID:     guestID,
		UserID:      userID,
		IncenseID:   t.ID,
		IncenseName: t.Name,
		Content:     content,
		Scene:       scene,
		CreatedAt:   time.Now(),
	}
	m.mu.Lock()
	m.wishes = append([]model.Wish{w}, m.wishes...)
	if len(m.wishes) > 500 {
		m.wishes = m.wishes[:500]
	}
	m.mu.Unlock()
	return w, nil
}

func (m *Memory) ListWishes(guestID string, userID int64, limit int) []model.Wish {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.Wish, 0, limit)
	for _, w := range m.wishes {
		// 已登录按 user_id 过滤；游客维持按 guest_id 过滤
		if userID > 0 {
			if w.UserID != userID {
				continue
			}
		} else if guestID != "" && w.GuestID != guestID {
			continue
		}
		out = append(out, w)
		if len(out) >= limit {
			break
		}
	}
	return out
}

func (m *Memory) StartBurn(guestID string, userID int64, incenseID, wishID string) (model.BurnSession, error) {
	t, ok := m.FindType(incenseID)
	if !ok {
		return model.BurnSession{}, ErrNotFound
	}
	now := time.Now()
	s := &model.BurnSession{
		ID:          newID("burn"),
		AppID:       "incense-wish",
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
	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()
	return *s, nil
}

func (m *Memory) GetSession(id string) (model.BurnSession, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return model.BurnSession{}, false
	}
	now := time.Now()
	if now.After(s.EndsAt) {
		s.Status = "done"
		s.Progress = 1
	} else {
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
	cp := *s
	return cp, true
}

func (m *Memory) BindGuest(guestID string, userID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if guestID == "" || userID <= 0 {
		return nil
	}
	// 只绑还没归属的游客数据，不抢别的账号已绑定的记录
	for i := range m.wishes {
		if m.wishes[i].GuestID == guestID && m.wishes[i].UserID == 0 {
			m.wishes[i].UserID = userID
		}
	}
	for _, s := range m.sessions {
		if s.GuestID == guestID && s.UserID == 0 {
			s.UserID = userID
		}
	}
	return nil
}
