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

func (m *Memory) StartScan(guestID string) (model.Scan, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	s := model.Scan{
		ID:          newID("scan"),
		AppID:       m.appID,
		GuestID:     guestID,
		DurationSec: ScanDurationSec,
		Status:      "scanning",
		StartedAt:   now,
		EndedAt:     now.Add(ScanDurationSec * time.Second),
	}
	m.scans = append(m.scans, s)
	return s, nil
}

func (m *Memory) GetScan(id string) (model.Scan, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.scans {
		if m.scans[i].ID == id {
			fillScanProgress(&m.scans[i])
			return m.scans[i], true
		}
	}
	return model.Scan{}, false
}

func (m *Memory) ListScans(guestID string, limit int) []model.Scan {
	m.mu.Lock()
	defer m.mu.Unlock()
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	out := make([]model.Scan, 0)
	for i := len(m.scans) - 1; i >= 0 && len(out) < limit; i-- {
		s := m.scans[i]
		if guestID != "" && s.GuestID != guestID {
			continue
		}
		fillScanProgress(&s)
		m.scans[i] = s
		out = append(out, s)
	}
	return out
}
