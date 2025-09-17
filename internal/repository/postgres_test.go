package repository

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewPostgresRepository_InvalidConnection(t *testing.T) {
	repo, err := NewPostgresRepository("invalid connection string")

	assert.Error(t, err)
	assert.Nil(t, repo)
}

func TestNewPostgresRepository_ValidConnection(t *testing.T) {
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:postgres@localhost:5432/url_test?sslmode=disable"
	}

	repo, err := NewPostgresRepository(connStr)
	if err != nil {
		t.Skip("PostgreSQL not available for testing")
	}

	assert.NoError(t, err)
	assert.NotNil(t, repo)
}

func TestPostgresRepository_Methods(t *testing.T) {
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		connStr = "postgres://postgres:postgres@localhost:5432/url_test?sslmode=disable"
	}

	repo, err := NewPostgresRepository(connStr)
	if err != nil {
		t.Skip("PostgreSQL not available for testing")
	}

	shortURL := "test123"
	err = repo.Save("https://example.com", shortURL)
	assert.NoError(t, err)

	originalURL, err := repo.GetOriginalURL(shortURL)
	assert.NoError(t, err)
	assert.Equal(t, "https://example.com", originalURL)

	foundShortURL, err := repo.GetShortURL("https://example.com")
	assert.NoError(t, err)
	assert.Equal(t, shortURL, foundShortURL)

	exists := repo.IsExistOriginalURL("https://example.com")
	assert.True(t, exists)

	exists = repo.IsExistShortURL(shortURL)
	assert.True(t, exists)

	err = repo.CleanupOldURLs()
	assert.NoError(t, err)
}
