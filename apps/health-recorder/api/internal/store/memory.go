package store

import (
	"sync"
	"time"

	"github.com/lumen/superapp-health-recorder/internal/model"
)

type Memory struct {
	mu      sync.RWMutex
	appID   string
	metrics []model.MetricType
	scans   []model.Scan
}

func NewMemory() *Memory {
	return &Memory{
		appID:   "health-recorder",
		metrics: defaultMetrics("health-recorder"),
	}
}

func (m *Memory) ListMetrics() []model.MetricType {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.MetricType, 0, len(m.metrics))
	for _, t := range m.metrics {
		if t.Status == 1 {
			out = append(out, t)
		}
	}
	return out
}

func (m *Memory) StartScan(guestID string, userID int64) (model.Scan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	s := model.Scan{
		ID:          newID("scan"),
		AppID:       m.appID,
		GuestID:     guestID,
		UserID:      userID,
		DurationSec: ScanDurationSec,
		Status:      "scanning",
		StartedAt:   now,
		EndedAt:     now.Add(ScanDurationSec * time.Second),
	}
	m.scans = append(m.scans, s)
	return s, nil
}

func (m *Memory) GetScan(id string, userID int64) (model.Scan, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.scans {
		if m.scans[i].ID != id {
			continue
		}
		// 登录用户只能看归属自己的记录；游客维持原行为（只按 id 查）
		if userID > 0 && m.scans[i].UserID != userID {
			return model.Scan{}, false
		}
		fillScanProgress(&m.scans[i])
		return m.scans[i], true
	}
	return model.Scan{}, false
}

func (m *Memory) ListScans(guestID string, userID int64, limit int) []model.Scan {
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	out := make([]model.Scan, 0)
	for i := len(m.scans) - 1; i >= 0 && len(out) < limit; i-- {
		s := m.scans[i]
		// 已登录按 user_id 过滤；游客维持按 guest_id 过滤
		if userID > 0 {
			if s.UserID != userID {
				continue
			}
		} else if guestID != "" && s.GuestID != guestID {
			continue
		}
		fillScanProgress(&s)
		m.scans[i] = s
		out = append(out, s)
	}
	return out
}

func (m *Memory) BindGuest(guestID string, userID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if guestID == "" || userID <= 0 {
		return nil
	}
	for i := range m.scans {
		// 只绑还没归属的游客数据，不抢别的账号已绑定的记录
		if m.scans[i].GuestID == guestID && m.scans[i].UserID == 0 {
			m.scans[i].UserID = userID
		}
	}
	return nil
}
