package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/server"
)

func main() {
	handler, err := server.NewHandler()
	if err != nil {
		log.Fatal(err)
	}

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8080"
	}

	apiServer := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API server listening on %s", addr)
	log.Fatal(apiServer.ListenAndServe())
}
