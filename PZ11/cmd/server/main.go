package main

import (
	"example.com/notes/internal/http/handlers"
	"example.com/notes/internal/repo"
	"log"
	"net/http"
)

func main() {
	m := handlers.Router(repo.New())
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", m))
}
