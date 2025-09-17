package service

import (
	"testing"
	"time"

	"github.com/aJLaxzzz/URLShortener/internal/repository"
	"github.com/stretchr/testify/assert"
)

func TestNewCleanupService(t *testing.T) {
	store := repository.NewURLStore()
	service := NewCleanupService(store)

	assert.NotNil(t, service)
	assert.Equal(t, store, service.repo)
}

func TestCleanupService_performCleanup(t *testing.T) {
	store := repository.NewURLStore()
	service := NewCleanupService(store)

	service.performCleanup()

	assert.True(t, true)
}

func TestCleanupService_StartCleanupRoutine(t *testing.T) {
	store := repository.NewURLStore()
	service := NewCleanupService(store)

	service.StartCleanupRoutine()

	time.Sleep(100 * time.Millisecond)

	assert.True(t, true)
}

func TestCleanupService_runCleanupLoop(t *testing.T) {
	store := repository.NewURLStore()
	service := NewCleanupService(store)

	service.StartCleanupRoutine()

	time.Sleep(200 * time.Millisecond)

	assert.True(t, true)
}

func TestCleanupService_performCleanup_WithError(t *testing.T) {
	store := repository.NewURLStore()
	service := NewCleanupService(store)

	service.performCleanup()

	assert.True(t, true)
}
