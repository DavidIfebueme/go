package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/sable/backend-wizards-stage0/internal/classify"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	client := classify.NewHTTPGenderizeClient("https://api.genderize.io", &http.Client{Timeout: 5 * time.Second})
	service := classify.NewService(client)
	handler := classify.NewHandler(service)

	mux := http.NewServeMux()
	mux.Handle("/api/classify", handler)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	log.Printf("server listening on :%s", port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
