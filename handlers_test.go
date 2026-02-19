package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestShorteningURL(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		wantStatus int
	}{
		{"валидный url", `{"url":"https://example.com"}`, http.StatusOK},
		{"невалидный url", `{"url":"test-example_com"}`, http.StatusBadRequest},
		{"невалидные данные", `{"test-example_com"}`, http.StatusBadRequest},
		{"пустой url", `{"url":""}`, http.StatusBadRequest},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("POST", "/shorten", strings.NewReader(tt.url))
			req.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()

			ShorteningURL(w, req)

			res := w.Result()
			defer res.Body.Close()

			contentType := res.Header.Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Ожидался Content-Type application/json, получено %s", contentType)
			}

			if res.StatusCode != tt.wantStatus {
				t.Errorf("Ожидался статус %d, получено %d", tt.wantStatus, res.StatusCode)
			}
		})
	}
}

func TestGetOriginalURL(t *testing.T) {
	originalShortener := shortener
	testShortener := NewURLShortener()
	shortener = testShortener
	defer func() { shortener = originalShortener }()

	testShortener.urls["abcd1234"] = "https://example.com"

	tests := []struct {
		name       string
		shortUrl   string
		wantStatus int
	}{
		{"несуществующий short_url", `test`, http.StatusNotFound},
		{"существующий url", `abcd1234`, http.StatusFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/"+tt.shortUrl, nil)

			chiCtx := chi.NewRouteContext()
			chiCtx.URLParams.Add("short_url", tt.shortUrl) //Нужно передавать только идентификатор
			req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, chiCtx))

			w := httptest.NewRecorder()

			GetOriginalURL(w, req)

			res := w.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Errorf("Ожидался статус %d, получено %d", tt.wantStatus, res.StatusCode)
			}

			if tt.wantStatus == http.StatusFound {
				location := res.Header.Get("Location")
				expected := "https://example.com"
				if location != expected {
					t.Errorf("Ожидался редирект на %s, получено %s", expected, location)
				}
			}
		})
	}
}
