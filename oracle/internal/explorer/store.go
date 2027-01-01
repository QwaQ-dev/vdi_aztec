package explorer

import (
	"database/sql"

	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("explorer: not found")
	ErrConflict     = errors.New("explorer: a different valid certificate already exists for this round")
	ErrInvalidRound = errors.New("explorer: invalid round")
)

type Store struct{ db *sql.DB }

func OpenStore(path string) (*Store, error) {
	db, err := sql.Open(driverName, path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, q := range []string{"PRAGMA journal_mode = WAL", "PRAGMA busy_timeout = 5000", proposalSchema, v2ExplorerSchema} {
		if _, err := db.Exec(q); err != nil {
			db.Close()
			return nil, fmt.Errorf("explorer: init database: %w", err)
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

type scanner interface{ Scan(...any) error }

func (s *Store) Prune(before int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, query := range []string{
		`DELETE FROM v2_attestations WHERE issued_at < ?`,
	} {
		if _, err := tx.Exec(query, before); err != nil {
			return err
		}
	}
	return tx.Commit()
}
