package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInit_InMemoryStorage(t *testing.T) {
	originalStorage := os.Getenv("STORAGE")
	originalConn := os.Getenv("POSTGRES_CONN")

	os.Setenv("STORAGE", "inmemory")
	os.Unsetenv("POSTGRES_CONN")

	defer func() {
		if originalStorage != "" {
			os.Setenv("STORAGE", originalStorage)
		} else {
			os.Unsetenv("STORAGE")
		}
		if originalConn != "" {
			os.Setenv("POSTGRES_CONN", originalConn)
		} else {
			os.Unsetenv("POSTGRES_CONN")
		}
	}()

	cfg := Init()

	assert.NotNil(t, cfg)
	assert.Equal(t, "inmemory", cfg.Storage)
	assert.NotNil(t, cfg.Repository)
	assert.NotNil(t, cfg.Service)
	assert.Nil(t, cfg.Cleanup)
}

func TestInit_EmptyStorage(t *testing.T) {
	originalStorage := os.Getenv("STORAGE")
	originalConn := os.Getenv("POSTGRES_CONN")

	os.Unsetenv("STORAGE")
	os.Unsetenv("POSTGRES_CONN")

	defer func() {
		if originalStorage != "" {
			os.Setenv("STORAGE", originalStorage)
		} else {
			os.Unsetenv("STORAGE")
		}
		if originalConn != "" {
			os.Setenv("POSTGRES_CONN", originalConn)
		} else {
			os.Unsetenv("POSTGRES_CONN")
		}
	}()

	cfg := Init()

	assert.NotNil(t, cfg)
	assert.Equal(t, "", cfg.Storage)
	assert.NotNil(t, cfg.Repository)
	assert.NotNil(t, cfg.Service)
	assert.Nil(t, cfg.Cleanup)
}

func TestInit_PostgresStorage(t *testing.T) {
	originalStorage := os.Getenv("STORAGE")
	originalConn := os.Getenv("POSTGRES_CONN")

	os.Setenv("STORAGE", "postgres")
	os.Setenv("POSTGRES_CONN", "postgres://user:pass@localhost/db?sslmode=disable")

	defer func() {
		if originalStorage != "" {
			os.Setenv("STORAGE", originalStorage)
		} else {
			os.Unsetenv("STORAGE")
		}
		if originalConn != "" {
			os.Setenv("POSTGRES_CONN", originalConn)
		} else {
			os.Unsetenv("POSTGRES_CONN")
		}
	}()

	cfg := Init()

	assert.NotNil(t, cfg)
	assert.Equal(t, "postgres", cfg.Storage)
	assert.NotNil(t, cfg.Repository)
	assert.NotNil(t, cfg.Service)
	assert.NotNil(t, cfg.Cleanup)
}
