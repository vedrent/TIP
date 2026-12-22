package core

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

type Note struct {
	ID      int64     `json:"id"`
	Title   string    `json:"title"`
	Content string    `json:"content"`
	Created time.Time `json:"created_at"`
	Updated time.Time `json:"updated_at"`
}
type NoteCreate struct {
	Title   string `json:"title" example:"Go" binding:"required"`
	Content string `json:"content" example:"API"`
}
type NoteUpdate struct {
	Title   *string `json:"title"`
	Content *string `json:"content"`
}

var Missing = errors.New("not found")
var Invalid = errors.New("bad input")

type Store interface {
	List(url.Values) ([]Note, error)
	Get(int64) (Note, error)
	Insert(NoteCreate) (Note, error)
	Update(int64, NoteUpdate) (Note, error)
	Delete(int64) error
}
type Service struct{ Store }

func (s Service) Create(d NoteCreate) (Note, error) {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" {
		return Note{}, Invalid
	}
	return s.Insert(d)
}
func (s Service) Patch(id int64, d NoteUpdate) (Note, error) {
	if d.Title == nil && d.Content == nil || d.Title != nil && strings.TrimSpace(*d.Title) == "" {
		return Note{}, Invalid
	}
	return s.Update(id, d)
}
