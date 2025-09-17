package service

import (
	"log"
	"time"

	"github.com/aJLaxzzz/URLShortener/internal/repository"
)

type CleanupService struct {
	repo repository.URLRepository
}

func NewCleanupService(repo repository.URLRepository) *CleanupService {
	return &CleanupService{repo: repo}
}

func (c *CleanupService) StartCleanupRoutine() {
	go c.runCleanupLoop()
}

func (c *CleanupService) runCleanupLoop() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()

	for range ticker.C {
		c.performCleanup()
	}
}

func (c *CleanupService) performCleanup() {
	log.Println("Starting cleanup of old URLs...")

	if err := c.repo.CleanupOldURLs(); err != nil {
		log.Printf("Error during cleanup: %v", err)
		return
	}

	log.Println("Cleanup completed successfully")
}
