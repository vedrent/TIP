package main

import (
	"example.com/profile/internal/work"
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"time"
)

func main() {
	http.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		f := work.Fib
		if r.URL.Query().Get("fast") == "1" {
			f = work.FibFast
		}
		start := time.Now()
		n := f(30)
		fmt.Fprintln(w, n, time.Since(start))
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
