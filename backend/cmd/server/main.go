package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/pushpendra996/click-cal-backend/internal/config"
	"github.com/pushpendra996/click-cal-backend/internal/handler"
	"github.com/pushpendra996/click-cal-backend/internal/openai"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	client := openai.NewClient(cfg.OpenAIAPIKey)
	analyzeHandler := handler.NewAnalyzeHandler(client)

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Food analysis endpoint
	mux.Handle("/analyze", analyzeHandler)

	addr := ":" + cfg.Port
	log.Printf("Click Cal API server starting on %s", addr)
	log.Printf("OpenAI API key configured (length: %d)", len(cfg.OpenAIAPIKey))

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
