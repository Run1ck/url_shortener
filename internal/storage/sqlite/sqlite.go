package sqlite

import (
	"database/sql"
	"errors"
	"url_shortener/internal/storage"

	"github.com/mattn/go-sqlite3"
)

type Storage struct {
	db *sql.DB
}

func New(storagePath string) (*Storage, error) {
	db, err := sql.Open("sqlite3", storagePath)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
CREATE TABLE IF NOT EXISTS url(
    id INTEGER PRIMARY KEY,
    alias TEXT NOT NULL UNIQUE,
    url TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS idx_alias ON url(alias);
`)
	if err != nil {
		return nil, err
	}

	return &Storage{db: db}, nil
}

func (s *Storage) SaveURL(urlToSave, alias string) error {
	_, err := s.db.Exec(`INSERT INTO url(url, alias) VALUES(?, ?)`, urlToSave, alias)

	if err != nil {
		sqliteErr, ok := err.(sqlite3.Error)
		if ok && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return storage.ErrURLAlreadyExists
		}
		return err
	}

	return nil
}

func (s *Storage) GetURL(alias string) (string, error) {
	var res string

	err := s.db.QueryRow(
		`SELECT url FROM url WHERE alias = ?`, alias).Scan(&res)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", storage.ErrURLNotFound
		}
		return "", err
	}

	return res, nil
}

func (s *Storage) DeleteURL(alias string) error {
	res, err := s.db.Exec(
		`DELETE FROM url WHERE alias = ?;`, alias)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return storage.ErrURLNotFound
	}

	return nil
}
