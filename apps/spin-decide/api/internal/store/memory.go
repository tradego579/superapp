package store

import (
	"strings"
	"sync"
	"time"

	"github.com/lumen/superapp-spin-decide/internal/model"
)

type Memory struct {
	mu      sync.Mutex
	wheels  map[string]model.Wheel
	records []model.Record
	appID   string
}

func NewMemory() *Memory {
	m := &Memory{wheels: map[string]model.Wheel{}, appID: "spin-decide"}
	for _, w := range defaultWheels(m.appID) {
		m.wheels[w.ID] = w
	}
	return m
}

func (m *Memory) ListWheels(guestID string) []model.Wheel {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Wheel, 0, len(m.wheels))
	for _, w := range m.wheels {
		if w.Status == 1 && (w.Builtin == 1 || w.GuestID == guestID) {
			out = append(out, w)
		}
	}
	return out
}

func (m *Memory) GetWheel(id string) (model.Wheel, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	w, ok := m.wheels[id]
	return w, ok
}

func (m *Memory) SaveWheel(w model.Wheel) (model.Wheel, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if w.ID == "" {
		w.ID = newID("wheel")
	}
	w.AppID = m.appID
	if w.Status == 0 {
		w.Status = 1
	}
	m.wheels[w.ID] = w
	return w, nil
}

func (m *Memory) Play(guestID, wheelID, tool string, extra map[string]interface{}) (model.Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	tool = strings.TrimSpace(tool)
	if tool == "" {
		tool = "wheel"
	}
	var wheel model.Wheel
	if tool == "wheel" {
		var ok bool
		wheel, ok = m.wheels[wheelID]
		if !ok {
			return model.Record{}, errString("转盘不存在")
		}
	}
	name, result := playResult(tool, wheel, extra)
	rec := model.Record{
		ID: newID("rec"), AppID: m.appID, GuestID: guestID,
		WheelID: wheel.ID, WheelName: name, Tool: tool, Result: result, CreatedAt: time.Now(),
	}
	m.records = append([]model.Record{rec}, m.records...)
	return rec, nil
}

func (m *Memory) ListRecords(guestID string, limit int) []model.Record {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Record, 0)
	for _, r := range m.records {
		if r.GuestID == guestID {
			out = append(out, r)
			if len(out) >= limit {
				break
			}
		}
	}
	return out
}

type errString string

func (e errString) Error() string { return string(e) }
