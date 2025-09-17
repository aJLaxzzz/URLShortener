package service

import (
	"math/rand"

	"github.com/aJLaxzzz/URLShortener/internal/repository"
)

const (
	shortURLLength = 10
	alphabet       = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz1234567890_"
)

type URLService struct {
	store repository.URLRepository
}

func NewURLService(store repository.URLRepository) *URLService {
	return &URLService{store: store}
}

func (s *URLService) createShortURL() string {
	shortenedURL := make([]byte, shortURLLength)

	for i := range shortenedURL {
		randomIndex := rand.Intn(len(alphabet))
		shortenedURL[i] = alphabet[randomIndex]
	}

	return string(shortenedURL)

}

func (s *URLService) SaveShortURL(originalURL string) (string, error) {
	exist := s.store.IsExistOriginalURL(originalURL)
	if exist {
		return s.store.GetShortURL(originalURL)
	}

	shortURL := s.createShortURL()
	exist = s.store.IsExistShortURL(shortURL)
	for exist {
		shortURL = s.createShortURL()
		exist = s.store.IsExistShortURL(shortURL)
	}
	s.store.Save(originalURL, shortURL)
	return shortURL, nil
}

func (s *URLService) GetOriginalURL(shortURL string) string {
	originalURL, _ := s.store.GetOriginalURL(shortURL)
	return originalURL
}

func (s *URLService) CleanupOldURLs() error {
	return s.store.CleanupOldURLs()
}
