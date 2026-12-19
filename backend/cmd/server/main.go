package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/Nastyaapv/ai-for-developers-project-386/backend/internal/httpapi"
	"github.com/Nastyaapv/ai-for-developers-project-386/backend/internal/web"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server, err := httpapi.Open(os.Getenv("DATABASE_PATH"))
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer func() { _ = server.Close() }()

	handler := server.Handler()
	if staticDir := os.Getenv("STATIC_DIR"); staticDir != "" {
		staticHandler, err := web.NewHandler(handler, staticDir)
		if err != nil {
			log.Fatalf("open static directory: %v", err)
		}
		handler = staticHandler
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("calendar api listening on :%s", port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
