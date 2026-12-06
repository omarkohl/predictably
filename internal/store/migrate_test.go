package store

import (
	"database/sql"
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func openRaw(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "raw.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func userVersion(t *testing.T, db *sql.DB) int {
	t.Helper()
	var v int
	if err := db.QueryRowContext(t.Context(), "PRAGMA user_version").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func countRows(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRowContext(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestMigrateAppliesAllMigrationsInOrder(t *testing.T) {
	db := openRaw(t)
	fsys := fstest.MapFS{
		"0002_fill.sql":   {Data: []byte("INSERT INTO items (name) VALUES ('a');")},
		"0001_create.sql": {Data: []byte("CREATE TABLE items (name TEXT NOT NULL);")},
	}

	if err := migrate(t.Context(), db, fsys); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	if got := userVersion(t, db); got != 2 {
		t.Errorf("user_version = %d, want 2", got)
	}
	if got := countRows(t, db, "items"); got != 1 {
		t.Errorf("rows = %d, want 1", got)
	}
}

func TestMigrateSkipsAppliedMigrations(t *testing.T) {
	db := openRaw(t)
	fsys := fstest.MapFS{
		"0001_create.sql": {Data: []byte("CREATE TABLE items (name TEXT NOT NULL);")},
		"0002_fill.sql":   {Data: []byte("INSERT INTO items (name) VALUES ('a');")},
	}

	for range 2 {
		if err := migrate(t.Context(), db, fsys); err != nil {
			t.Fatalf("migrate: %v", err)
		}
	}

	if got := countRows(t, db, "items"); got != 1 {
		t.Errorf("rows = %d, want 1", got)
	}
}

func TestMigrateRollsBackAFailingMigration(t *testing.T) {
	db := openRaw(t)
	fsys := fstest.MapFS{
		"0001_create.sql": {Data: []byte("CREATE TABLE items (name TEXT NOT NULL);")},
		"0002_broken.sql": {Data: []byte("CREATE TABLE other (x INTEGER); INSERT INTO missing VALUES (1);")},
	}

	if err := migrate(t.Context(), db, fsys); err == nil {
		t.Fatal("migrate succeeded, want an error")
	}

	if got := userVersion(t, db); got != 1 {
		t.Errorf("user_version = %d, want 1", got)
	}
	var n int
	err := db.QueryRowContext(t.Context(),
		"SELECT count(*) FROM sqlite_schema WHERE name = 'other'").Scan(&n)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Error("table of the failed migration exists, want it rolled back")
	}
}

func TestMigrateRefusesADatabaseFromANewerVersion(t *testing.T) {
	db := openRaw(t)
	if _, err := db.ExecContext(t.Context(), "PRAGMA user_version = 5"); err != nil {
		t.Fatal(err)
	}
	fsys := fstest.MapFS{"0001_create.sql": {Data: []byte("CREATE TABLE items (name TEXT);")}}

	if err := migrate(t.Context(), db, fsys); err == nil {
		t.Fatal("migrate succeeded, want an error")
	}
}

func TestMigrateRejectsBadlyNumberedFiles(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"gap": {
			"0001_a.sql": {Data: []byte("SELECT 1;")},
			"0003_c.sql": {Data: []byte("SELECT 1;")},
		},
		"duplicate": {
			"0001_a.sql": {Data: []byte("SELECT 1;")},
			"0001_b.sql": {Data: []byte("SELECT 1;")},
		},
		"no number": {
			"init.sql": {Data: []byte("SELECT 1;")},
		},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			db := openRaw(t)
			if err := migrate(t.Context(), db, fsys); err == nil {
				t.Fatal("migrate succeeded, want an error")
			}
			if got := userVersion(t, db); got != 0 {
				t.Errorf("user_version = %d, want 0", got)
			}
		})
	}
}

func TestPersonsFromBeforeTheAddedTimeCountAsAddedWithTheSession(t *testing.T) {
	db := openRaw(t)
	all, err := fs.Sub(migrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	before := fstest.MapFS{}
	for _, name := range []string{"0001_init.sql", "0002_sessions.sql", "0003_claims.sql", "0004_answers.sql", "0005_predictions.sql"} {
		data, err := fs.ReadFile(all, name)
		if err != nil {
			t.Fatal(err)
		}
		before[name] = &fstest.MapFile{Data: data}
	}
	if err := migrate(t.Context(), db, before); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"INSERT INTO session_code (code) VALUES ('abcde')",
		"INSERT INTO session (id, code, title, state, created_at) VALUES (1, 'abcde', 'T', 'open', 42)",
		"INSERT INTO person (session_id, position, name) VALUES (1, 0, 'Ana')",
	} {
		if _, err := db.ExecContext(t.Context(), stmt); err != nil {
			t.Fatal(err)
		}
	}

	if err := migrate(t.Context(), db, all); err != nil {
		t.Fatal(err)
	}

	var added int64
	if err := db.QueryRowContext(t.Context(), "SELECT added_at FROM person").Scan(&added); err != nil {
		t.Fatal(err)
	}
	if added != 42 {
		t.Errorf("added_at = %d, want 42 (the session's creation time)", added)
	}
}
