package repository

type URLRepository interface {
	Save(originalURL, shortURL string) error
	GetOriginalURL(shortURL string) (string, error)
	GetShortURL(originalURL string) (string, error)
	IsExistOriginalURL(originalURL string) bool
	IsExistShortURL(shortURL string) bool
	CleanupOldURLs() error
}
