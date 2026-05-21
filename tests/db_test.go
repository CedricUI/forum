package tests

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	projectdb "forum/internal/db"

	_ "github.com/mattn/go-sqlite3"
)

func withTempDir(t *testing.T) func() {
	t.Helper()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	tmp := t.TempDir()
	if err := os.Chdir(tmp); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}

	return func() {
		if err := os.Chdir(wd); err != nil {
			t.Fatalf("restore wd: %v", err)
		}
	}
}

func TestOpenDBEnablesForeignKeys(t *testing.T) {
	restore := withTempDir(t)
	defer restore()

	database, err := projectdb.OpenDB()
	if err != nil {
		t.Fatalf("OpenDB returned error: %v", err)
	}
	defer database.Close()

	var enabled int
	if err := database.QueryRow("PRAGMA foreign_keys;").Scan(&enabled); err != nil {
		t.Fatalf("query pragma: %v", err)
	}

	if enabled != 1 {
		t.Fatalf("expected foreign_keys=1, got %d", enabled)
	}
}

func TestInitDBExecutesSchemaFile(t *testing.T) {
	restore := withTempDir(t)
	defer restore()

	if err := os.MkdirAll("database", 0o755); err != nil {
		t.Fatalf("mkdir database: %v", err)
	}

	schemaPath := filepath.Join("database", "schema.sql")
	schema := "CREATE TABLE example (id INTEGER PRIMARY KEY, name TEXT NOT NULL);"
	if err := os.WriteFile(schemaPath, []byte(schema), 0o644); err != nil {
		t.Fatalf("write schema: %v", err)
	}

	database, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}
	defer database.Close()

	projectdb.InitDB(database)

	var tableName string
	err = database.QueryRow(`
		SELECT name
		FROM sqlite_master
		WHERE type = 'table' AND name = 'example'
	`).Scan(&tableName)
	if err != nil {
		t.Fatalf("schema was not applied: %v", err)
	}

	if tableName != "example" {
		t.Fatalf("expected table example, got %q", tableName)
	}
}
