package store

import "testing"

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := New(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestNewStore(t *testing.T) {
	s := newTestStore(t)
	_ = s
}

func TestMigrations_CreatesAllTables(t *testing.T) {
	s := newTestStore(t)
	tables := []string{"repo", "workflow", "run", "job", "step", "run_log", "schema_version"}
	for _, table := range tables {
		var name string
		err := s.reader.QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %s should exist: %v", table, err)
		}
	}
}

func TestMigrations_Idempotent(t *testing.T) {
	s := newTestStore(t)
	if err := s.runMigrations(); err != nil {
		t.Fatalf("second migration run should be idempotent: %v", err)
	}
}

func TestSchemaVersion_Tracked(t *testing.T) {
	s := newTestStore(t)
	var version int
	err := s.reader.QueryRow("SELECT MAX(version) FROM schema_version").Scan(&version)
	if err != nil {
		t.Fatal(err)
	}
	if version != 2 {
		t.Errorf("version = %d, want 2", version)
	}
}

func TestPragmas_ForeignKeys(t *testing.T) {
	s := newTestStore(t)
	var fk int
	s.reader.QueryRow("PRAGMA foreign_keys").Scan(&fk)
	if fk != 1 {
		t.Error("foreign_keys should be enabled")
	}
}

func TestPragmas_WAL(t *testing.T) {
	s := newTestStore(t)
	var mode string
	s.reader.QueryRow("PRAGMA journal_mode").Scan(&mode)
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
}
