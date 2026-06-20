package repositories

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type SQLiteStore struct {
	db *sql.DB
}

func NewSQLiteStore(path string) (*SQLiteStore, error) {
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
			release_date TEXT DEFAULT '',
			price TEXT DEFAULT '',
			first_seen DATETIME DEFAULT CURRENT_TIMESTAMP,
			notified INTEGER DEFAULT 0
		)
	`); err != nil {
		return nil, fmt.Errorf("create table: %w", err)
	}

	for _, col := range []string{"release_date", "price"} {
		exists, err := columnExists(db, "seen_products", col)
		if err != nil {
			return nil, fmt.Errorf("check column %s: %w", col, err)
		}
		if !exists {
			if _, err := db.Exec(
				fmt.Sprintf("ALTER TABLE seen_products ADD COLUMN %s TEXT DEFAULT ''", col),
			); err != nil {
				return nil, fmt.Errorf("add column %s: %w", col, err)
			}
		}
	}

	return &SQLiteStore{db: db}, nil
}

func columnExists(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer rows.Close()

	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var defVal *string

		if err := rows.Scan(&cid, &name, &colType, &notNull, &defVal, &pk); err != nil {
			return false, err
		}
		if name == column {
			return true, nil
		}
	}
	return false, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) NeedsNotification(productID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM seen_products WHERE product_id = ? AND notified = 1", productID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("query: %w", err)
	}
	return count == 0, nil
}

func (s *SQLiteStore) Exists(productID int64) (bool, error) {
	var count int
	err := s.db.QueryRow(
		"SELECT COUNT(*) FROM seen_products WHERE product_id = ?", productID,
	).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("query: %w", err)
	}
	return count > 0, nil
}

func (s *SQLiteStore) Insert(productID int64, title, releaseDate, price string) error {
	_, err := s.db.Exec(
		"INSERT INTO seen_products (product_id, title, release_date, price, first_seen, notified) VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP, 0)",
		productID, title, releaseDate, price,
	)
	if err != nil {
		return fmt.Errorf("insert: %w", err)
	}
	return nil
}

func (s *SQLiteStore) HasChanged(productID int64, releaseDate, price string) (bool, error) {
	var storedRelease, storedPrice string
	err := s.db.QueryRow(
		"SELECT release_date, price FROM seen_products WHERE product_id = ?", productID,
	).Scan(&storedRelease, &storedPrice)
	if err != nil {
		if err == sql.ErrNoRows {
			return true, nil
		}
		return false, fmt.Errorf("query: %w", err)
	}
	return storedRelease != releaseDate || storedPrice != price, nil
}

func (s *SQLiteStore) UpdateData(productID int64, releaseDate, price string) error {
	_, err := s.db.Exec(
		"UPDATE seen_products SET release_date = ?, price = ?, notified = 0 WHERE product_id = ?",
		releaseDate, price, productID,
	)
	if err != nil {
		return fmt.Errorf("update: %w", err)
	}
	return nil
}

func (s *SQLiteStore) MarkNotified(productIDs []int64) error {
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
