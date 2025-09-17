package repository

import (
	"sync"
	"time"
)

type URLRecord struct {
	OriginalURL string
	ShortURL    string
	CreatedAt   time.Time
}

type URLStore struct {
	mu              sync.RWMutex
	shortToOriginal map[string]*URLRecord
	originalToShort map[string]*URLRecord
}

func NewURLStore() *URLStore {
	return &URLStore{
		originalToShort: make(map[string]*URLRecord),
		shortToOriginal: make(map[string]*URLRecord),
	}
}

func (store *URLStore) Save(originalURL, shortURL string) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	record := &URLRecord{
		OriginalURL: originalURL,
		ShortURL:    shortURL,
		CreatedAt:   time.Now(),
	}

	store.originalToShort[originalURL] = record
	store.shortToOriginal[shortURL] = record

	return nil

}

func (store *URLStore) GetOriginalURL(shortURL string) (string, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	record, exist := store.shortToOriginal[shortURL]
	if !exist {
		return "", nil
	}

	return record.OriginalURL, nil

}

func (store *URLStore) GetShortURL(originalURL string) (string, error) {
	store.mu.RLock()
	defer store.mu.RUnlock()

	record, exist := store.originalToShort[originalURL]
	if !exist {
		return "", nil
	}
	return record.ShortURL, nil

}

func (store *URLStore) IsExistOriginalURL(originalURL string) bool {
	store.mu.RLock()
	defer store.mu.RUnlock()

	_, exist := store.originalToShort[originalURL]
	return exist
}

func (store *URLStore) IsExistShortURL(shortURL string) bool {
	store.mu.RLock()
	defer store.mu.RUnlock()

	_, exist := store.shortToOriginal[shortURL]
	return exist
}

func (store *URLStore) CleanupOldURLs() error {
	store.mu.Lock()
	defer store.mu.Unlock()

	threshold := time.Now().AddDate(0, 0, -7)

	for short, record := range store.shortToOriginal {
		if record.CreatedAt.Before(threshold) {
			delete(store.shortToOriginal, short)
			delete(store.originalToShort, record.OriginalURL)
		}
	}

	return nil
}
