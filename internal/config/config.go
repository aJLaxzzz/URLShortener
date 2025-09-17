package config

import (
	"log"
	"os"

	"github.com/aJLaxzzz/URLShortener/internal/repository"
	"github.com/aJLaxzzz/URLShortener/internal/service"
)

type AppConfig struct {
	Repository repository.URLRepository
	Service    *service.URLService
	Cleanup    *service.CleanupService
	Storage    string
}

func Init() *AppConfig {
	storageType := os.Getenv("STORAGE")
	var repo repository.URLRepository

	if storageType == "postgres" {
		connStr := os.Getenv("POSTGRES_CONN")
		pgRepo, err := repository.NewPostgresRepository(connStr)
		if err != nil {
			log.Fatal(err)
		}
		repo = pgRepo
	} else {
		repo = repository.NewURLStore()
	}

	s := service.NewURLService(repo)
	var cleanup *service.CleanupService
	if storageType == "postgres" {
		cleanup = service.NewCleanupService(repo)
		cleanup.StartCleanupRoutine()
	}

	return &AppConfig{
		Repository: repo,
		Service:    s,
		Cleanup:    cleanup,
		Storage:    storageType,
	}
}
