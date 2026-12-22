package api

import (
	"example.com/pz3-http/internal/storage"
	"net/http/httptest"
	"testing"
)

func TestTasks(t *testing.T) {
	h := NewHandlers(storage.NewMemoryStore())
	w := httptest.NewRecorder()
	h.ListTasks(w, httptest.NewRequest("GET", "/tasks?q=test", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	h.GetTask(w, httptest.NewRequest("GET", "/tasks/x", nil))
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}
