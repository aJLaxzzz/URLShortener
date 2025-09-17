package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

type PostgresRepository struct {
	db *sql.DB
}

func NewPostgresRepository(connStr string) (*PostgresRepository, error) {
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return &PostgresRepository{db: db}, nil
}

func (r *PostgresRepository) GetOriginalURL(shortURL string) (string, error) {
	var original string
	err := r.db.QueryRow(`SELECT original_url FROM urls WHERE short_url=$1`, shortURL).Scan(&original)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return original, err
}

func (r *PostgresRepository) GetShortURL(originalURL string) (string, error) {
	var short string
	err := r.db.QueryRow(`SELECT short_url FROM urls WHERE original_url=$1`, originalURL).Scan(&short)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return short, err
}

func (r *PostgresRepository) IsExistOriginalURL(originalURL string) bool {
	short, _ := r.GetShortURL(originalURL)
	return short != ""
}

func (r *PostgresRepository) IsExistShortURL(shortURL string) bool {
	orig, _ := r.GetOriginalURL(shortURL)
	return orig != ""
}

func (r *PostgresRepository) CleanupOldURLs() error {
	_, err := r.db.Exec(`
        DELETE FROM urls 
        WHERE created_at < NOW() - INTERVAL '7 days'
    `)
	return err
}

func (r *PostgresRepository) Save(originalURL, shortURL string) (err error) {
	tx, err := r.db.Begin()
	if err != nil {
		return fmt.Errorf("db.Begin: %w", err)
	}

	defer func() {
		if err != nil {
			if rollbackErr := tx.Rollback(); rollbackErr != nil {
				err = fmt.Errorf("tx.Rollback: %w, during error: %v", rollbackErr, err)
			}
		} else {
			if commitErr := tx.Commit(); commitErr != nil {
				err = fmt.Errorf("tx.Commit: %w", commitErr)
			}
		}
	}()

	if r.shortURLExists(tx, shortURL) {
		return fmt.Errorf("short url already exists")
	}

	return r.save(tx, originalURL, shortURL)
}

func (r *PostgresRepository) save(tx *sql.Tx, originalURL, shortURL string) error {
	_, err := tx.Exec(`
        INSERT INTO urls (original_url, short_url)
        VALUES ($1, $2)
    `, originalURL, shortURL)
	return err
}

func (r *PostgresRepository) shortURLExists(tx *sql.Tx, shortURL string) bool {
	var count int
	tx.QueryRow(`SELECT COUNT(*) FROM urls WHERE short_url=$1`, shortURL).Scan(&count)
	return count != 0
}
