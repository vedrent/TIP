package main

import (
	"example.com/notes/internal/http/handlers"
	"example.com/notes/internal/repo"
	"log"
	"net/http"
	"os"
)

func main() {
	s, e := repo.Open(os.Getenv("DATABASE_URL"))
	if e != nil {
		log.Fatal(e)
	}
	defer s.DB.Close()
	m := handlers.Router(s)
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", m))
}
