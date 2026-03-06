package handler

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/pushpendra996/click-cal-backend/internal/openai"
)

type AnalyzeHandler struct {
	client *openai.Client
}

func NewAnalyzeHandler(client *openai.Client) *AnalyzeHandler {
	return &AnalyzeHandler{client: client}
}

type errorResponse struct {
	Error string `json:"error"`
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

func (h *AnalyzeHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "only POST is allowed")
		return
	}

	// 10 MB max
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		log.Printf("parse multipart: %v", err)
		writeError(w, http.StatusBadRequest, "invalid multipart form data")
		return
	}

	file, header, err := r.FormFile("image")
	if err != nil {
		log.Printf("form file: %v", err)
		writeError(w, http.StatusBadRequest, "missing 'image' field in form data")
		return
	}
	defer file.Close()

	// Validate content type
	ct := header.Header.Get("Content-Type")
	validTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/heic": true,
		"image/webp": true,
	}
	if ct != "" && !validTypes[ct] {
		writeError(w, http.StatusBadRequest, "unsupported image type: "+ct)
		return
	}

	imageData, err := io.ReadAll(file)
	if err != nil {
		log.Printf("read image: %v", err)
		writeError(w, http.StatusBadRequest, "failed to read image data")
		return
	}

	if len(imageData) == 0 {
		writeError(w, http.StatusBadRequest, "empty image data")
		return
	}

	log.Printf("Analyzing image: %s (%d bytes)", header.Filename, len(imageData))

	result, err := h.client.AnalyzeFood(imageData)
	if err != nil {
		log.Printf("analyze food: %v", err)
		writeError(w, http.StatusBadGateway, "failed to analyze food image: "+err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(result)
}
