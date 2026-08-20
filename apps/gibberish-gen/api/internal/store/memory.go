package store

import (
	"strings"
	"sync"
	"time"

	"github.com/lumen/superapp-gibberish-gen/internal/model"
)

type Memory struct {
	mu         sync.Mutex
	categories map[string]model.Category
	templates  []model.Template
	records    []model.Record
	appID      string
}

func NewMemory() *Memory {
	m := &Memory{
		categories: map[string]model.Category{},
		appID:      "gibberish-gen",
		templates:  defaultTemplates("gibberish-gen"),
	}
	for _, c := range defaultCategories(m.appID) {
		m.categories[c.ID] = c
	}
	return m
}

func (m *Memory) ListCategories(kind string) []model.Category {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Category, 0, len(m.categories))
	for _, c := range m.categories {
		if c.Status == 1 && (kind == "" || c.Kind == kind) {
			out = append(out, c)
		}
	}
	return out
}

func (m *Memory) GetCategory(id string) (model.Category, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	c, ok := m.categories[id]
	return c, ok
}

func (m *Memory) ListTemplates(categoryID string) []model.Template {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Template, 0)
	for _, t := range m.templates {
		if t.Status == 1 && (categoryID == "" || t.CategoryID == categoryID) {
			out = append(out, t)
		}
	}
	return out
}

func (m *Memory) Generate(guestID, categoryID, topic string) (model.Record, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cat, ok := m.categories[categoryID]
	if !ok || cat.Status != 1 {
		return model.Record{}, errString("分类不存在")
	}
	tpls := make([]model.Template, 0)
	for _, t := range m.templates {
		if t.Status == 1 && t.CategoryID == cat.ID {
			tpls = append(tpls, t)
		}
	}
	if len(tpls) == 0 {
		return model.Record{}, errString("暂无模板")
	}
	rec := model.Record{
		ID: newID("rec"), AppID: m.appID, GuestID: guestID,
		CategoryID: cat.ID, CategoryName: cat.Name, Topic: strings.TrimSpace(topic),
		Result: generateText(cat, tpls, topic), CreatedAt: time.Now(),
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
