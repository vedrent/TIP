package main

import (
	"context"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"os"
	"time"
)

func main() {
	_ = godotenv.Load()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL required")
	}
	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("openDB error: %v", err)
	}
	defer db.Close()
	repo := NewRepo(db)
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	titles := []string{"Сделать ПЗ №5", "Купить кофе", "Проверить отчёты"}
	for _, title := range titles {
		id, err := repo.CreateTask(ctx, title)
		if err != nil {
			log.Fatalf("CreateTask error: %v", err)
		}
		log.Printf("Inserted task id=%d (%s)", id, title)
	}
	ctxList, cancelList := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelList()
	tasks, err := repo.ListTasks(ctxList)
	if err != nil {
		log.Fatalf("ListTasks error: %v", err)
	}
	fmt.Println("=== Tasks ===")
	for _, t := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			t.ID, t.Title, t.Done, t.CreatedAt.Format(time.RFC3339))
	}
	start := time.Now()
	if err = repo.CreateMany(ctxList, []string{"Go", "SQL"}); err != nil {
		log.Fatal(err)
	}
	todo, err := repo.ListDone(ctxList, false)
	if err != nil {
		log.Fatal(err)
	}
	one, err := repo.FindByID(ctxList, todo[0].ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Pending", len(todo), "first", one.Title)
	s := db.Stats()
	fmt.Println("Batch + reads", time.Since(start), "open", s.OpenConnections, "waits", s.WaitCount)
}
