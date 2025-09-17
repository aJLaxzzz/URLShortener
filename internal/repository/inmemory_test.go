package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewURLStore(t *testing.T) {
	store := NewURLStore()

	assert.NotNil(t, store)
	assert.NotNil(t, store.shortToOriginal)
	assert.NotNil(t, store.originalToShort)
}

func TestURLStore_Save(t *testing.T) {
	store := NewURLStore()

	originalURL := "https://example.com"
	shortURL := "test123456"

	err := store.Save(originalURL, shortURL)

	assert.NoError(t, err)
	assert.True(t, store.IsExistOriginalURL(originalURL))
	assert.True(t, store.IsExistShortURL(shortURL))
}

func TestURLStore_GetOriginalURL(t *testing.T) {
	store := NewURLStore()

	originalURL := "https://example.com"
	shortURL := "test123456"

	store.Save(originalURL, shortURL)

	retrieved, err := store.GetOriginalURL(shortURL)
	assert.NoError(t, err)
	assert.Equal(t, originalURL, retrieved)

	retrieved, err = store.GetOriginalURL("nonexistent")
	assert.NoError(t, err)
	assert.Empty(t, retrieved)
}

func TestURLStore_GetShortURL(t *testing.T) {
	store := NewURLStore()

	originalURL := "https://example.com"
	shortURL := "test123456"

	store.Save(originalURL, shortURL)

	retrieved, err := store.GetShortURL(originalURL)
	assert.NoError(t, err)
	assert.Equal(t, shortURL, retrieved)
}

func TestURLStore_IsExist(t *testing.T) {
	store := NewURLStore()

	originalURL := "https://example.com"
	shortURL := "test123456"

	store.Save(originalURL, shortURL)

	assert.True(t, store.IsExistOriginalURL(originalURL))
	assert.True(t, store.IsExistShortURL(shortURL))
	assert.False(t, store.IsExistOriginalURL("https://nonexistent.com"))
	assert.False(t, store.IsExistShortURL("nonexistent"))
}

func TestURLStore_CleanupOldURLs(t *testing.T) {
	store := NewURLStore()

	err := store.CleanupOldURLs()
	assert.NoError(t, err)
}

func TestURLStore_GetShortURL_NotFound(t *testing.T) {
	store := NewURLStore()

	shortURL, err := store.GetShortURL("https://nonexistent.com")
	assert.NoError(t, err)
	assert.Empty(t, shortURL)
}

func TestURLStore_CleanupOldURLs_WithOldRecords(t *testing.T) {
	store := NewURLStore()

	store.shortToOriginal["old"] = &URLRecord{
		OriginalURL: "https://old.com",
		CreatedAt:   time.Now().Add(-8 * 24 * time.Hour),
	}

	store.shortToOriginal["new"] = &URLRecord{
		OriginalURL: "https://new.com",
		CreatedAt:   time.Now(),
	}

	err := store.CleanupOldURLs()
	assert.NoError(t, err)

	_, existsOld := store.shortToOriginal["old"]
	_, existsNew := store.shortToOriginal["new"]

	assert.False(t, existsOld)
	assert.True(t, existsNew)
}
