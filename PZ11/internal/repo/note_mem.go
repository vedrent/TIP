package repo

import (
	"example.com/notes/internal/core"
	"net/url"
	"strings"
	"sync"
	"time"
)

type Memory struct {
	mu    sync.Mutex
	seq   int64
	items map[int64]core.Note
}

func New() *Memory { return &Memory{items: make(map[int64]core.Note)} }
func (m *Memory) List(q url.Values) ([]core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []core.Note{}
	for _, n := range m.items {
		if strings.Contains(n.Title, q.Get("q")) {
			out = append(out, n)
		}
	}
	return out, nil
}
func (m *Memory) Get(id int64) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.items[id]
	if !ok {
		return n, core.Missing
	}
	return n, nil
}
func (m *Memory) Insert(d core.NoteCreate) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	now := time.Now().UTC()
	n := core.Note{ID: m.seq, Title: d.Title, Content: d.Content, Created: now, Updated: now}
	m.items[n.ID] = n
	return n, nil
}
func (m *Memory) Update(id int64, d core.NoteUpdate) (core.Note, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n, ok := m.items[id]
	if !ok {
		return n, core.Missing
	}
	if d.Title != nil {
		n.Title = *d.Title
	}
	if d.Content != nil {
		n.Content = *d.Content
	}
	n.Updated = time.Now().UTC()
	m.items[id] = n
	return n, nil
}
func (m *Memory) Delete(id int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.items[id]; !ok {
		return core.Missing
	}
	delete(m.items, id)
	return nil
}
