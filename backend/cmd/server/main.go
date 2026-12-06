package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/BuzinD/ai-for-developers-project-386/backend/internal/server"
)

func main() {
	handler, err := server.NewHandler()
	if err != nil {
		log.Fatal(err)
	}
	if frontendDir := os.Getenv("FRONTEND_DIR"); frontendDir != "" {
		handler = withFrontend(handler, frontendDir)
	}

	addr := os.Getenv("API_ADDR")
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	} else if addr == "" {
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

func withFrontend(api http.Handler, frontendDir string) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("GET /assets/", http.FileServer(http.Dir(frontendDir)))

	index := filepath.Join(frontendDir, "index.html")
	servePage := func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, index)
	}
	for _, route := range []string{
		"GET /{$}",
		"GET /booking",
		"GET /booking/{id}",
		"GET /booking/{id}/{$}",
		"GET /admin/event-types/new",
		"GET /admin/bookings",
	} {
		mux.HandleFunc(route, servePage)
	}
	return mux
}
