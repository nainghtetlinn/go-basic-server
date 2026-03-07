package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/nainghtetlinn/go-basic-server/handlers"
	"github.com/nainghtetlinn/go-basic-server/store"
)

func main() {
	store := store.NewMemoryStore()

	handler := handlers.NewURLHandler(store)

	http.HandleFunc("/", handlers.HomePage)
	http.HandleFunc("/shorten", handler.ShortenURL)
	http.HandleFunc("/r/", handler.RedirectURL)

	fmt.Println("Server running on port :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
