package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Store holds dual handles: writer (MaxOpenConns=1) and reader (MaxOpenConns=4).
type Store struct {
	writer *sql.DB
	reader *sql.DB
}

// New opens (or creates) the SQLite database at dbPath, applies pragmas, and runs migrations.
func New(dbPath string) (*Store, error) {
	writer, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open writer: %w", err)
	}
	writer.SetMaxOpenConns(1)

	reader, err := sql.Open("sqlite", dbPath)
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("open reader: %w", err)
	}
	reader.SetMaxOpenConns(4)

	s := &Store{writer: writer, reader: reader}

	if err := s.applyPragmas(); err != nil {
		s.Close()
		return nil, fmt.Errorf("pragmas: %w", err)
	}

	if err := s.runMigrations(); err != nil {
		s.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}

	return s, nil
}

// applyPragmas sets WAL mode and tuning pragmas on both handles.
func (s *Store) applyPragmas() error {
	pragmas := []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
		"PRAGMA cache_size=-2000",
	}
	for _, db := range []*sql.DB{s.writer, s.reader} {
		for _, p := range pragmas {
			if _, err := db.Exec(p); err != nil {
				return fmt.Errorf("%s: %w", p, err)
			}
		}
	}
	return nil
}

// Close closes both database handles.
func (s *Store) Close() error {
	werr := s.writer.Close()
	rerr := s.reader.Close()
	if werr != nil {
		return werr
	}
	return rerr
}
