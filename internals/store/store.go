package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS seen_products (
			product_id INTEGER PRIMARY KEY,
			title TEXT NOT NULL,
			first_seen DATETIME DEFAULT CURRENT_TIMESTAMP,
			notified INTEGER DEFAULT 0
		)
	`); err != nil {
		return nil, fmt.Errorf("create table: %w", err)
	}

	return &Store{db: db}, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) NeedsNotification(productID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM seen_products WHERE product_id = ? AND notified = 1", productID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("query: %w", err)
	}
	return count == 0, nil
}

func (s *Store) Exists(productID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM seen_products WHERE product_id = ?", productID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("query: %w", err)
	}
	return count > 0, nil
}

func (s *Store) Insert(productID int64, title string) error {
	_, err := s.db.Exec(
		"INSERT INTO seen_products (product_id, title, first_seen, notified) VALUES (?, ?, CURRENT_TIMESTAMP, 0)",
		productID, title,
	)
	if err != nil {
		return fmt.Errorf("insert: %w", err)
	}
	return nil
}

func (s *Store) MarkNotified(productIDs []int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare("UPDATE seen_products SET notified = 1 WHERE product_id = ?")
	if err != nil {
		return fmt.Errorf("prepare: %w", err)
	}
	defer stmt.Close()

	for _, id := range productIDs {
		if _, err := stmt.Exec(id); err != nil {
			return fmt.Errorf("exec: %w", err)
		}
	}

	return tx.Commit()
}
