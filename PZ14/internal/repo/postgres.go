package repo

import (
	"database/sql"
	"example.com/notes/internal/core"
	_ "github.com/jackc/pgx/v5/stdlib"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type SQL struct {
	DB   *sql.DB
	slow bool
}

func Open(dsn string) (*SQL, error) {
	db, e := sql.Open("pgx", dsn)
	if e != nil {
		return nil, e
	}
	n, _ := strconv.Atoi(os.Getenv("POOL"))
	if n <= 0 {
		n = 8
	}
	db.SetMaxOpenConns(n)
	db.SetMaxIdleConns(n)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
	if e = db.Ping(); e != nil {
		db.Close()
		return nil, e
	}
	return &SQL{db, os.Getenv("BASELINE") == "1"}, nil
}

const fields = "id,title,content,created_at,updated_at"

func scan(row interface{ Scan(...any) error }) (core.Note, error) {
	var n core.Note
	e := row.Scan(&n.ID, &n.Title, &n.Content, &n.Created, &n.Updated)
	if e == sql.ErrNoRows {
		e = core.Missing
	}
	return n, e
}
func (s *SQL) Get(id int64) (core.Note, error) {
	return scan(s.DB.QueryRow("SELECT "+fields+" FROM notes WHERE id=$1", id))
}
func (s *SQL) Insert(d core.NoteCreate) (core.Note, error) {
	return scan(s.DB.QueryRow("INSERT INTO notes(title,content) VALUES($1,$2) RETURNING "+fields, d.Title, d.Content))
}
func (s *SQL) Update(id int64, d core.NoteUpdate) (core.Note, error) {
	return scan(s.DB.QueryRow("UPDATE notes SET title=coalesce($2,title), content=coalesce($3,content) WHERE id=$1 RETURNING "+fields, id, d.Title, d.Content))
}
func (s *SQL) Delete(id int64) error {
	_, e := scan(s.DB.QueryRow("DELETE FROM notes WHERE id=$1 RETURNING "+fields, id))
	return e
}
func (s *SQL) List(q url.Values) ([]core.Note, error) {
	out := []core.Note{}
	query := "SELECT " + fields + " FROM notes "
	var args []any
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	switch {
	case q.Get("ids") != "":
		ids := []int64{}
		for _, v := range strings.Split(q.Get("ids"), ",") {
			id, e := strconv.ParseInt(v, 10, 64)
			if e != nil || len(ids) >= 100 {
				return nil, core.Invalid
			}
			ids = append(ids, id)
		}
		if s.slow {
			for _, id := range ids {
				n, e := s.Get(id)
				if e == core.Missing {
					continue
				}
				if e != nil {
					return nil, e
				}
				out = append(out, n)
			}
			return out, nil
		}
		query += "WHERE id=ANY($1) ORDER BY id"
		args = []any{ids}
	case q.Get("q") != "":
		query += "WHERE to_tsvector('simple',title) @@ plainto_tsquery('simple',$1) ORDER BY id LIMIT $2"
		args = []any{q.Get("q"), limit}
	case q.Get("before") != "":
		id, e := strconv.ParseInt(q.Get("before"), 10, 64)
		if e != nil {
			return nil, core.Invalid
		}
		query += "WHERE (created_at,id)<(SELECT created_at,id FROM notes WHERE id=$1) ORDER BY created_at DESC,id DESC LIMIT $2"
		args = []any{id, limit}
	default:
		off, _ := strconv.Atoi(q.Get("offset"))
		if off < 0 {
			return nil, core.Invalid
		}
		query += "ORDER BY created_at DESC,id DESC LIMIT $1 OFFSET $2"
		args = []any{limit, off}
	}
	rows, e := s.DB.Query(query, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	for rows.Next() {
		n, e := scan(rows)
		if e != nil {
			return nil, e
		}
		out = append(out, n)
	}
	return out, rows.Err()
}
