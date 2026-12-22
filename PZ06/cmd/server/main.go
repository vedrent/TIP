package main

import (
	"example.com/pz6-gorm/internal/db"
	"example.com/pz6-gorm/internal/httpapi"
	"example.com/pz6-gorm/internal/models"
	"log"
	"net/http"
)

func main() {
	d := db.Connect()
	if err := d.AutoMigrate(&models.User{}, &models.Note{}, &models.Tag{}); err != nil {
		log.Fatal("migrate:", err)
	}
	r := httpapi.BuildRouter(d)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", r))
}
