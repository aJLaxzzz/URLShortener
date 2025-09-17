package service

import (
	"testing"

	"github.com/aJLaxzzz/URLShortener/internal/repository"
	"github.com/stretchr/testify/assert"
)

func TestNewURLService(t *testing.T) {
	store := repository.NewURLStore()
	service := NewURLService(store)

	assert.NotNil(t, service)
	assert.Equal(t, store, service.store)
}

func TestURLService_SaveShortURL(t *testing.T) {
	store := repository.NewURLStore()
	service := NewURLService(store)

	originalURL := "https://example.com"

	shortURL, err := service.SaveShortURL(originalURL)
	assert.NoError(t, err)
	assert.NotEmpty(t, shortURL)
	assert.Len(t, shortURL, shortURLLength)

	shortURL2, err := service.SaveShortURL(originalURL)
	assert.NoError(t, err)
	assert.Equal(t, shortURL, shortURL2)
}

func TestURLService_GetOriginalURL(t *testing.T) {
	store := repository.NewURLStore()
	service := NewURLService(store)

	originalURL := "https://example.com"
	shortURL, _ := service.SaveShortURL(originalURL)

	retrievedURL := service.GetOriginalURL(shortURL)
	assert.Equal(t, originalURL, retrievedURL)

	nonExistentURL := service.GetOriginalURL("nonexistent")
	assert.Empty(t, nonExistentURL)
}

func TestURLService_CleanupOldURLs(t *testing.T) {
	store := repository.NewURLStore()
	service := NewURLService(store)

	err := service.CleanupOldURLs()
	assert.NoError(t, err)
}

func TestURLService_SaveShortURL_ExistingURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := NewURLService(store)

	originalURL := "https://example.com"

	shortURL1, err1 := svc.SaveShortURL(originalURL)
	assert.NoError(t, err1)
	assert.NotEmpty(t, shortURL1)

	shortURL2, err2 := svc.SaveShortURL(originalURL)
	assert.NoError(t, err2)
	assert.NotEmpty(t, shortURL2)

	assert.Equal(t, shortURL1, shortURL2)
}

func TestURLService_SaveShortURL_EmptyURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := NewURLService(store)

	shortURL, err := svc.SaveShortURL("")
	assert.NoError(t, err)
	assert.NotEmpty(t, shortURL)
}

func TestURLService_SaveShortURL_InvalidURL(t *testing.T) {
	store := repository.NewURLStore()
	svc := NewURLService(store)

	shortURL, err := svc.SaveShortURL("invalid-url")
	assert.NoError(t, err)
	assert.NotEmpty(t, shortURL)
}
