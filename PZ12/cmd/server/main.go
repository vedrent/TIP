package main

import (
	_ "example.com/notes/docs"
	"example.com/notes/internal/http/handlers"
	"example.com/notes/internal/repo"
	swagger "github.com/swaggo/http-swagger/v2"
	"log"
	"net/http"
)

// @title Notes API
// @version 1.0
// @BasePath /api/v1
func main() {
	m := handlers.Router(repo.New())
	m.Handle("/docs/", swagger.Handler())
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", m))
}
