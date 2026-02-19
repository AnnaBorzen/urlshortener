package main

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

var shortener = NewURLShortener()

// ShorteningURL POST
func ShorteningURL(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var requestData struct {
		URL string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&requestData); err != nil {
		WriteError(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	result, err := shortener.Shorten(requestData.URL)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"short_url":    result,
		"original_url": requestData.URL,
	})
}

// GetOriginalURL GET
func GetOriginalURL(w http.ResponseWriter, r *http.Request) {
	shortUrlStr := chi.URLParam(r, "short_url")
	originalURL, err := shortener.GetOriginal(shortUrlStr)
	if err != nil {
		WriteError(w, http.StatusNotFound, "URL not found")
		return
	}

	http.Redirect(w, r, originalURL, http.StatusFound)
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func WriteError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	})
}
