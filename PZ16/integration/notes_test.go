package integration

import (
	"encoding/json"
	"example.com/notes/internal/core"
	"example.com/notes/internal/http/handlers"
	"example.com/notes/internal/repo"
	"fmt"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type suite struct {
	t     *testing.T
	url   string
	store *repo.SQL
}

func setup(t *testing.T) *suite {
	dsn := os.Getenv("TEST_DSN")
	if dsn == "" {
		t.Skip("set TEST_DSN")
	}
	require.True(t, strings.HasPrefix(dsn, "postgres://") && strings.HasSuffix(dsn, "@127.0.0.1:15416/tip16_test?sslmode=disable"))
	s, e := repo.Open(dsn)
	require.NoError(t, e)
	db := s.DB
	t.Cleanup(func() { db.Close() })
	var name string
	require.NoError(t, db.QueryRow("SELECT current_database()").Scan(&name))
	require.Equal(t, "tip16_test", name)
	db.SetMaxOpenConns(1)
	_, e = db.Exec("CREATE TEMP TABLE anchor(n int);SET search_path=pg_temp")
	require.NoError(t, e)
	schema, e := os.ReadFile("../schema.sql")
	require.NoError(t, e)
	_, e = db.Exec(strings.ReplaceAll(string(schema), "bump_time()", "pg_temp.bump_time()"))
	require.NoError(t, e)
	_, e = db.Exec("INSERT INTO notes(title,content) VALUES ('seed','fixture')")
	require.NoError(t, e)
	ts := httptest.NewServer(handlers.Router(s))
	t.Cleanup(ts.Close)
	return &suite{t, ts.URL, s}
}
func (s *suite) call(method, path, body string, status int) []byte {
	t := s.t
	t.Helper()
	r, e := http.NewRequest(method, s.url+"/notes"+path, strings.NewReader(body))
	require.NoError(t, e)
	r.Header.Set("Content-Type", "application/json")
	res, e := http.DefaultClient.Do(r)
	require.NoError(t, e)
	defer res.Body.Close()
	b, e := io.ReadAll(res.Body)
	require.NoError(t, e)
	require.Equal(t, status, res.StatusCode, string(b))
	t.Log(method, path, status)
	if status != 204 {
		require.True(t, json.Valid(b))
		require.Contains(t, res.Header.Get("Content-Type"), "application/json")
	} else {
		require.Empty(t, b)
	}
	return b
}
func TestCreateRead(t *testing.T) {
	s := setup(t)
	var n, got core.Note
	require.NoError(t, json.Unmarshal(s.call("POST", "", "{\"title\":\"Go\",\"content\":\"abc\"}", 201), &n))
	require.Positive(t, n.ID)
	require.NoError(t, json.Unmarshal(s.call("GET", fmt.Sprintf("/%d", n.ID), "", 200), &got))
	require.Equal(t, n, got)
	row, e := s.store.Get(n.ID)
	require.NoError(t, e)
	require.Equal(t, "Go", row.Title)
	require.Equal(t, "abc", row.Content)
}
func TestChangeDelete(t *testing.T) {
	s := setup(t)
	b := s.call("PATCH", "/1", "{\"title\":\"new\"}", 200)
	require.Contains(t, string(b), "new")
	row, e := s.store.Get(1)
	require.NoError(t, e)
	require.Equal(t, "new", row.Title)
	require.Equal(t, "fixture", row.Content)
	s.call("DELETE", "/1", "", 204)
	_, e = s.store.Get(1)
	require.ErrorIs(t, e, core.Missing)
	s.call("GET", "/1", "", 404)
}
func TestInvalidAndList(t *testing.T) {
	s := setup(t)
	s.call("POST", "", "{}", 400)
	s.call("POST", "", "{", 400)
	s.call("GET", "/abc", "", 400)
	s.call("GET", "/999", "", 404)
	var rows []core.Note
	require.NoError(t, json.Unmarshal(s.call("GET", "?q=seed&limit=1", "", 200), &rows))
	require.Len(t, rows, 1)
	require.Equal(t, "seed", rows[0].Title)
}
