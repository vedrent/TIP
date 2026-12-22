package main

import (
	"context"
	"encoding/json"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

type Claims struct {
	Role string
	Kind string
	jwt.RegisteredClaims
}
type key struct{}

var secret = []byte(os.Getenv("JWT_SECRET"))
var revoked = map[string]time.Time{}
var mu sync.Mutex

func issue(c Claims, kind string, ttl time.Duration) string {
	c.Kind = kind
	c.ID = uuid.NewString()
	c.IssuedAt = jwt.NewNumericDate(time.Now())
	c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(ttl))
	s, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString(secret)
	if err != nil {
		panic(err)
	}
	return s
}
func parse(s, kind string) *Claims {
	c := new(Claims)
	tok, e := jwt.ParseWithClaims(s, c, func(*jwt.Token) (any, error) { return secret, nil }, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if e != nil || !tok.Valid || c.Kind != kind {
		return nil
	}
	return c
}
func send(w http.ResponseWriter, n int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(n)
	json.NewEncoder(w).Encode(v)
}
func deny(w http.ResponseWriter, n int) { send(w, n, map[string]string{"error": http.StatusText(n)}) }
func pair(w http.ResponseWriter, c Claims) {
	send(w, 200, map[string]string{"access": issue(c, "access", 15*time.Minute), "refresh": issue(c, "refresh", 7*24*time.Hour)})
}
func refresh(w http.ResponseWriter, r *http.Request) {
	var d struct{ Refresh string }
	if json.NewDecoder(r.Body).Decode(&d) != nil {
		deny(w, 400)
		return
	}
	c := parse(d.Refresh, "refresh")
	if c == nil {
		deny(w, 401)
		return
	}
	mu.Lock()
	for id, exp := range revoked {
		if time.Now().After(exp) {
			delete(revoked, id)
		}
	}
	_, used := revoked[c.ID]
	revoked[c.ID] = c.ExpiresAt.Time
	mu.Unlock()
	if used {
		deny(w, 401)
		return
	}
	pair(w, *c)
}
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s := r.Header.Get("Authorization")
		if len(s) < 8 || s[:7] != "Bearer " {
			deny(w, 401)
			return
		}
		c := parse(s[7:], "access")
		if c == nil {
			deny(w, 401)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), key{}, c)))
	}
}
func admin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Value(key{}).(*Claims).Role != "admin" {
			deny(w, 403)
			return
		}
		next(w, r)
	}
}
func main() {
	pass := os.Getenv("DEMO_PASSWORD")
	if len(secret) < 32 || len(pass) < 8 {
		log.Fatal("JWT_SECRET and DEMO_PASSWORD required")
	}
	hash, e := bcrypt.GenerateFromPassword([]byte(pass), 12)
	if e != nil {
		log.Fatal(e)
	}
	roles := map[string]string{"1": "admin", "2": "user"}
	m := http.NewServeMux()
	m.HandleFunc("POST /api/v1/login", func(w http.ResponseWriter, r *http.Request) {
		var d struct{ Email, Password string }
		if json.NewDecoder(r.Body).Decode(&d) != nil {
			deny(w, 400)
			return
		}
		for id, role := range roles {
			if d.Email == role+"@example.com" && bcrypt.CompareHashAndPassword(hash, []byte(d.Password)) == nil {
				pair(w, Claims{Role: role, RegisteredClaims: jwt.RegisteredClaims{Subject: id}})
				return
			}
		}
		deny(w, 401)
	})
	m.HandleFunc("POST /api/v1/refresh", refresh)
	m.HandleFunc("GET /api/v1/me", auth(func(w http.ResponseWriter, r *http.Request) {
		c := r.Context().Value(key{}).(*Claims)
		send(w, 200, map[string]string{"sub": c.Subject, "role": c.Role})
	}))
	m.HandleFunc("GET /api/v1/admin/stats", auth(admin(func(w http.ResponseWriter, r *http.Request) { send(w, 200, map[string]int{"users": len(roles)}) })))
	m.HandleFunc("GET /api/v1/users/{id}", auth(func(w http.ResponseWriter, r *http.Request) {
		c := r.Context().Value(key{}).(*Claims)
		id := r.PathValue("id")
		if c.Role != "admin" && id != c.Subject {
			deny(w, 403)
			return
		}
		if roles[id] == "" {
			deny(w, 404)
			return
		}
		send(w, 200, map[string]string{"id": id, "role": roles[id]})
	}))
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	log.Fatal(http.ListenAndServe("127.0.0.1:"+port, m))
}
