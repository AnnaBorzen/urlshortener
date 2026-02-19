package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"regexp"
	"sync"
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", errors.New("invalid URL")
	}

	us.mu.Lock()
	defer us.mu.Unlock()

	// Проверяем, не сокращали ли мы этот URL раньше
	for short, long := range us.urls {
		if long == originalURL {
			return short, nil
		}
	}

	var shortURL string
	for {
		shortURL = generateShortID()
		if _, exists := us.urls[shortURL]; !exists {
			break
		}
	}

	us.urls[shortURL] = originalURL
	return shortURL, nil
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()
	originalURL, exists := us.urls[shortID]
	if !exists {
		return "", errors.New("not found URL")
	}
	return originalURL, nil
}

// generateShortID генерирует случайный короткий идентификатор
func generateShortID() string {
	bytes := make([]byte, 6) // 6 байт = 8 символов в base64
	if _, err := rand.Read(bytes); err != nil {
		panic(err)
	}
	return base64.URLEncoding.EncodeToString(bytes)
}

// isValidURL проверяет корректность URL
func isValidURL(str string) bool {
	// Регулярное выражение для HTTP/HTTPS URL
	pattern := `^(http|https)://([a-zA-Z0-9-]+\.)+[a-zA-Z]{2,}(/[-a-zA-Z0-9@:%_+.~#?&//=]*)?$`
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return false
	}
	return regex.MatchString(str)
}
