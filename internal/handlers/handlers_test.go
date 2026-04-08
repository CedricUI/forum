package handlers

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"forum/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

const testSchema = `
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT NOT NULL UNIQUE,
    username TEXT NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_id INTEGER NOT NULL,
    expires_at DATETIME NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL UNIQUE
);

CREATE TABLE posts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    content TEXT NOT NULL,
    created_at TEXT NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);

CREATE TABLE post_categories (
    post_id INTEGER NOT NULL,
    category_id INTEGER NOT NULL,
    PRIMARY KEY (post_id, category_id),
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);

CREATE TABLE post_likes (
    user_id INTEGER NOT NULL,
    post_id INTEGER NOT NULL,
    value INTEGER NOT NULL CHECK (value IN (-1, 1)),
    PRIMARY KEY (user_id, post_id),
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
);
`

func setupTestDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("impossible d'ouvrir la base de test: %v", err)
	}

	if _, err := db.Exec(testSchema); err != nil {
		t.Fatalf("impossible d'initialiser le schema de test: %v", err)
	}

	return db
}

func TestNewHandlers(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)
	if h == nil {
		t.Fatal("NewHandlers a retourné nil")
	}
	if h.DB != db {
		t.Fatal("NewHandlers n'a pas initialisé le champ DB correctement")
	}
}

func TestInsertCategorie(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)

	err, id := h.InsertCategorie("Programmation")
	if err != nil {
		t.Fatalf("InsertCategorie a retourné une erreur inattendue: %v", err)
	}
	if id != "1" {
		t.Fatalf("InsertCategorie a retourné un id inattendu: got %q, want %q", id, "1")
	}

	// Vérifie que la catégorie existe réellement en base.
	var name string
	if err := db.QueryRow("SELECT name FROM categories WHERE id = ?", 1).Scan(&name); err != nil {
		t.Fatalf("Impossible de lire la catégorie depuis la base: %v", err)
	}
	if name != "Programmation" {
		t.Fatalf("Nom de catégorie inattendu: got %q, want %q", name, "Programmation")
	}
}

func TestGetPostByID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)

	_, err := db.Exec(`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`, "test@example.com", "alice", "hash")
	if err != nil {
		t.Fatalf("Erreur d'insertion d'utilisateur: %v", err)
	}

	_, err = db.Exec(`INSERT INTO categories (name) VALUES (?)`, "Golang")
	if err != nil {
		t.Fatalf("Erreur d'insertion de catégorie: %v", err)
	}

	_, err = db.Exec(`INSERT INTO posts (user_id, title, content, created_at) VALUES (?, ?, ?, ?)`, 1, "Mon titre", "Contenu du post", "2026-04-07 12:00:00")
	if err != nil {
		t.Fatalf("Erreur d'insertion de post: %v", err)
	}

	_, err = db.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, 1, 1)
	if err != nil {
		t.Fatalf("Erreur d'insertion de post_categories: %v", err)
	}

	_, err = db.Exec(`INSERT INTO post_likes (user_id, post_id, value) VALUES (?, ?, ?)`, 1, 1, 1)
	if err != nil {
		t.Fatalf("Erreur d'insertion de post_likes: %v", err)
	}

	post, err := h.GetPostByID(1)
	if err != nil {
		t.Fatalf("GetPostByID a échoué: %v", err)
	}

	if post.PostID != 1 {
		t.Fatalf("PostID inattendu: got %d, want %d", post.PostID, 1)
	}
	if post.Title != "Mon titre" {
		t.Fatalf("Title inattendu: got %q, want %q", post.Title, "Mon titre")
	}
	if post.Categorie != "Golang" {
		t.Fatalf("Categorie inattendue: got %q, want %q", post.Categorie, "Golang")
	}
	if post.Username != "alice" {
		t.Fatalf("Username inattendu: got %q, want %q", post.Username, "alice")
	}
	if post.Like != 1 {
		t.Fatalf("Like inattendu: got %d, want %d", post.Like, 1)
	}
}

func TestInsertPost(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)

	_, err := db.Exec(`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`, "user@example.com", "eve", "hash")
	if err != nil {
		t.Fatalf("Erreur d'insertion d'utilisateur: %v", err)
	}

	_, err = db.Exec(`INSERT INTO categories (name) VALUES (?)`, "Informatique")
	if err != nil {
		t.Fatalf("Erreur d'insertion de catégorie: %v", err)
	}

	expires := time.Now().Add(time.Hour).Format(time.RFC3339)
	_, err = db.Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, "session-001", 1, expires)
	if err != nil {
		t.Fatalf("Erreur d'insertion de session: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "session-001"})

	err, postID := h.InsertPost(req, models.Post{
		Categorie: "1",
		Title:     "Nouveau titre",
		Contenue:  "Contenu du post",
	})
	if err != nil {
		t.Fatalf("InsertPost a échoué: %v", err)
	}
	if postID == "" {
		t.Fatal("InsertPost a retourné un ID vide")
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM posts WHERE title = ?", "Nouveau titre").Scan(&count); err != nil {
		t.Fatalf("Impossible de vérifier le post en base: %v", err)
	}
	if count != 1 {
		t.Fatalf("Nombre de posts attendus incorrect: got %d, want %d", count, 1)
	}

	if err := db.QueryRow("SELECT COUNT(*) FROM post_categories WHERE post_id = ? AND category_id = ?", postID, 1).Scan(&count); err != nil {
		t.Fatalf("Impossible de vérifier le lien post/catégorie: %v", err)
	}
	if count != 1 {
		t.Fatalf("Lien post/catégorie attendu manquant: got %d, want %d", count, 1)
	}
}

func TestGetUserFromSession(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)

	_, err := db.Exec(`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`, "test@example.com", "bob", "hash")
	if err != nil {
		t.Fatalf("Erreur d'insertion d'utilisateur: %v", err)
	}

	expires := time.Now().Add(time.Hour).Format(time.RFC3339)
	_, err = db.Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, "session123", 1, expires)
	if err != nil {
		t.Fatalf("Erreur d'insertion de session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "session123"})

	user := h.GetUserFromSession(req)
	if user == nil {
		t.Fatal("GetUserFromSession a retourné nil mais la session est valide")
	}
	if user.Username != "bob" {
		t.Fatalf("Username inattendu: got %q, want %q", user.Username, "bob")
	}
}

func TestGetUserFromSessionExpired(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)

	_, err := db.Exec(`INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`, "test@example.com", "carol", "hash")
	if err != nil {
		t.Fatalf("Erreur d'insertion d'utilisateur: %v", err)
	}

	expires := time.Now().Add(-time.Hour).Format(time.RFC3339)
	_, err = db.Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, "session-expired", 1, expires)
	if err != nil {
		t.Fatalf("Erreur d'insertion de session expirée: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "session-expired"})

	user := h.GetUserFromSession(req)
	if user != nil {
		t.Fatal("GetUserFromSession a retourné un utilisateur pour une session expirée")
	}
}

func TestShowPostHandlerInvalidID(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	h := NewHandlers(db)
	req := httptest.NewRequest(http.MethodGet, "/post/abc", nil)
	w := httptest.NewRecorder()

	h.ShowPostHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("ShowPostHandler a retourné le mauvais statut: got %d, want %d", w.Code, http.StatusBadRequest)
	}
	if !strings.Contains(w.Body.String(), "ID invalide") {
		t.Fatalf("ShowPostHandler a renvoyé un corps inattendu: %q", w.Body.String())
	}
}
