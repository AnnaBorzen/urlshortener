package main

import "testing"

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("короткий ID: %s", shortID)
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	originalShortener := shortener
	testShortener := NewURLShortener()
	shortener = testShortener
	defer func() { shortener = originalShortener }()

	testShortener.urls["abcd1234"] = "https://example.com"

	tests := []struct {
		name     string
		shortUrl string
		wantErr  bool
	}{
		{"существующий short_url", "abcd1234", false},
		{"не существующий short_url", "hfdusfvv", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			url, err := shortener.GetOriginal(tt.shortUrl)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && url != "https://example.com" {
				t.Errorf("неверный URL: %s", url)
			}
		})
	}
}
