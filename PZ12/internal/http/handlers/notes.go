package handlers

import (
	"encoding/json"
	"example.com/notes/internal/core"
	"log"
	"net/http"
	"strconv"
)

type Handler struct{ svc core.Service }
type Problem struct {
	Error string `json:"error"`
}

func reply(w http.ResponseWriter, status int, v any, e error) {
	if e != nil {
		switch e {
		case core.Invalid:
			status = 400
		case core.Missing:
			status = 404
		default:
			log.Print(e)
			status = 500
		}
		v = Problem{http.StatusText(status)}
	}
	if status == 204 {
		w.WriteHeader(status)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
func Router(s core.Store) *http.ServeMux {
	m := http.NewServeMux()
	h := Handler{core.Service{Store: s}}
	m.HandleFunc("GET /api/v1/notes", h.List)
	m.HandleFunc("POST /api/v1/notes", h.Create)
	m.HandleFunc("GET /api/v1/notes/{id}", h.Get)
	m.HandleFunc("PATCH /api/v1/notes/{id}", h.Patch)
	m.HandleFunc("DELETE /api/v1/notes/{id}", h.Delete)
	return m
}

// @Summary List notes
// @Accept json
// @Produce json
// @Success 200 {array} core.Note
// @Failure 400 {object} Problem
// @Failure 404 {object} Problem
// @Router /notes [get]
func (h Handler) List(w http.ResponseWriter, r *http.Request) {
	v, e := h.svc.List(r.URL.Query())
	reply(w, 200, v, e)
}

// @Summary Create notes
// @Accept json
// @Produce json
// @Param note body core.NoteCreate true "Note"
// @Success 201 {object} core.Note
// @Failure 400 {object} Problem
// @Failure 404 {object} Problem
// @Router /notes [post]
func (h Handler) Create(w http.ResponseWriter, r *http.Request) {
	var d core.NoteCreate
	if json.NewDecoder(r.Body).Decode(&d) != nil {
		reply(w, 400, nil, core.Invalid)
		return
	}
	v, e := h.svc.Create(d)
	reply(w, 201, v, e)
}

// @Summary Get notes
// @Accept json
// @Produce json
// @Param id path int true "Note ID"
// @Success 200 {object} core.Note
// @Failure 400 {object} Problem
// @Failure 404 {object} Problem
// @Router /notes/{id} [get]
func (h Handler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		reply(w, 400, nil, core.Invalid)
		return
	}
	v, e := h.svc.Get(id)
	reply(w, 200, v, e)
}

// @Summary Patch notes
// @Accept json
// @Produce json
// @Param id path int true "Note ID"
// @Param note body core.NoteUpdate true "Note"
// @Success 200 {object} core.Note
// @Failure 400 {object} Problem
// @Failure 404 {object} Problem
// @Router /notes/{id} [patch]
func (h Handler) Patch(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		reply(w, 400, nil, core.Invalid)
		return
	}
	var d core.NoteUpdate
	if json.NewDecoder(r.Body).Decode(&d) != nil {
		reply(w, 400, nil, core.Invalid)
		return
	}
	v, e := h.svc.Patch(id, d)
	reply(w, 200, v, e)
}

// @Summary Delete notes
// @Accept json
// @Produce json
// @Param id path int true "Note ID"
// @Success 204 ""
// @Failure 400 {object} Problem
// @Failure 404 {object} Problem
// @Router /notes/{id} [delete]
func (h Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		reply(w, 400, nil, core.Invalid)
		return
	}
	e := h.svc.Delete(id)
	reply(w, 204, nil, e)
}
