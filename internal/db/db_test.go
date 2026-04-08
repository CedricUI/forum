package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "github.com/mattn/go-sqlite3"
)

func TestOpenDBCreatesForumDatabase(t *testing.T) {
	tmpDir := t.TempDir()
	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("impossible de lire le répertoire courant: %v", err)
	}
	defer func() {
		_ = os.Chdir(currentDir)
	}()

	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("impossible de changer de répertoire: %v", err)
	}

	db, err := OpenDB()
	if err != nil {
		t.Fatalf("OpenDB a échoué: %v", err)
	}
	defer db.Close()

	if _, err := os.Stat(filepath.Join(tmpDir, "forum.db")); err != nil {
		t.Fatalf("Le fichier forum.db n'a pas été créé: %v", err)
	}
}

func TestInitDBCreatesTables(t *testing.T) {
	currentDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("impossible de lire le répertoire courant: %v", err)
	}
	defer func() {
		_ = os.Chdir(currentDir)
	}()

	repoRoot, err := filepath.Abs(filepath.Join(currentDir, "..", ".."))
	if err != nil {
		t.Fatalf("impossible de résoudre le chemin du repo: %v", err)
	}

	if err := os.Chdir(repoRoot); err != nil {
		t.Fatalf("impossible de revenir à la racine du repo: %v", err)
	}

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("impossible d'ouvrir la base en mémoire: %v", err)
	}
	defer db.Close()

	InitDB(db)

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("InitDB n'a pas créé la table users: %v", err)
	}
}
