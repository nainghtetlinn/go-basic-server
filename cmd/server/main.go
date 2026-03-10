package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/nainghtetlinn/go-basic-server/handlers"
	"github.com/nainghtetlinn/go-basic-server/store"
)

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.RequestURI, time.Since(start))
	})
}

func main() {
	store := store.NewMemoryStore()

	handler := handlers.NewURLHandler(store)

	mux := http.NewServeMux()

	fs := http.FileServer(http.Dir("./static"))
	mux.Handle("/static/", http.StripPrefix("/static/", fs))

	mux.HandleFunc("/", handlers.HomePage)
	mux.HandleFunc("/shorten", handler.ShortenURL)
	mux.HandleFunc("/r/", handler.RedirectURL)

	srv := &http.Server{
		Addr:         ":8080",
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	fmt.Println("Server running on port :8080")

	log.Fatal(srv.ListenAndServe())
}
