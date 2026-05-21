package tests

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"forum/internal/handlers"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

func repoRoot(t *testing.T) string {
	t.Helper()

	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed")
	}

	return filepath.Clean(filepath.Join(filepath.Dir(file), ".."))
}

func newTestHandler(t *testing.T) *handlers.Handler {
	t.Helper()

	database, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("open memory db: %v", err)
	}

	schema, err := os.ReadFile(filepath.Join(repoRoot(t), "database", "schema.sql"))
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}

	if _, err := database.Exec(string(schema)); err != nil {
		t.Fatalf("apply schema: %v", err)
	}

	t.Cleanup(func() {
		database.Close()
	})

	return handlers.NewHandlers(database)
}

func TestInsertUserStoresHashedPasswordAndRejectsDuplicates(t *testing.T) {
	h := newTestHandler(t)

	if err := h.InsertUser("alice", "alice@example.com", "secret123"); err != nil {
		t.Fatalf("InsertUser returned error: %v", err)
	}

	var hashed string
	err := h.DB.QueryRow(`
		SELECT password_hash
		FROM users
		WHERE email = ?
	`, "alice@example.com").Scan(&hashed)
	if err != nil {
		t.Fatalf("query inserted user: %v", err)
	}

	if hashed == "secret123" {
		t.Fatal("password was stored unhashed")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte("secret123")); err != nil {
		t.Fatalf("stored hash does not match original password: %v", err)
	}

	if err := h.InsertUser("bob", "alice@example.com", "another-secret"); err == nil || err.Error() != "email_exists" {
		t.Fatalf("expected email_exists error, got %v", err)
	}

	if err := h.InsertUser("alice", "other@example.com", "another-secret"); err == nil || err.Error() != "username_exists" {
		t.Fatalf("expected username_exists error, got %v", err)
	}
}

func TestGetUserFromSessionHandlesMissingValidAndExpiredSessions(t *testing.T) {
	h := newTestHandler(t)

	passwordHash, err := bcrypt.GenerateFromPassword([]byte("secret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("generate hash: %v", err)
	}

	result, err := h.DB.Exec(`
		INSERT INTO users (email, username, password_hash)
		VALUES (?, ?, ?)
	`, "alice@example.com", "alice", string(passwordHash))
	if err != nil {
		t.Fatalf("insert user: %v", err)
	}

	userID64, err := result.LastInsertId()
	if err != nil {
		t.Fatalf("last insert id: %v", err)
	}
	userID := int(userID64)

	validExpiry := time.Now().Add(time.Hour).Format(time.RFC3339)
	if _, err := h.DB.Exec(`
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES (?, ?, ?)
	`, "valid-session", userID, validExpiry); err != nil {
		t.Fatalf("insert valid session: %v", err)
	}

	expiredExpiry := time.Now().Add(-time.Hour).Format(time.RFC3339)
	if _, err := h.DB.Exec(`
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES (?, ?, ?)
	`, "expired-session", userID, expiredExpiry); err != nil {
		t.Fatalf("insert expired session: %v", err)
	}

	reqWithoutCookie := httptest.NewRequest(http.MethodGet, "/", nil)
	if user := h.GetUserFromSession(reqWithoutCookie); user != nil {
		t.Fatalf("expected nil user without cookie, got %+v", user)
	}

	reqValid := httptest.NewRequest(http.MethodGet, "/", nil)
	reqValid.AddCookie(&http.Cookie{Name: "session_id", Value: "valid-session"})

	user := h.GetUserFromSession(reqValid)
	if user == nil {
		t.Fatal("expected valid user, got nil")
	}
	if user.Id != userID || user.Username != "alice" {
		t.Fatalf("unexpected user returned: %+v", user)
	}

	reqExpired := httptest.NewRequest(http.MethodGet, "/", nil)
	reqExpired.AddCookie(&http.Cookie{Name: "session_id", Value: "expired-session"})
	if user := h.GetUserFromSession(reqExpired); user != nil {
		t.Fatalf("expected nil user for expired session, got %+v", user)
	}
}

func TestGetAnyPostsReturnsPostsAndValidatesFilters(t *testing.T) {
	h := newTestHandler(t)

	if _, err := h.DB.Exec(`
		INSERT INTO users (id, email, username, password_hash)
		VALUES (1, 'alice@example.com', 'alice', 'hash')
	`); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	if _, err := h.DB.Exec(`
		INSERT INTO categories (id, name)
		VALUES (1, 'Go'), (2, 'SQLite')
	`); err != nil {
		t.Fatalf("insert categories: %v", err)
	}

	if _, err := h.DB.Exec(`
		INSERT INTO posts (id, user_id, title, content, created_at)
		VALUES (1, 1, 'Premier post', 'Contenu test', '2026-05-21T10:00:00Z')
	`); err != nil {
		t.Fatalf("insert post: %v", err)
	}

	if _, err := h.DB.Exec(`
		INSERT INTO post_categories (post_id, category_id)
		VALUES (1, 1), (1, 2)
	`); err != nil {
		t.Fatalf("insert post categories: %v", err)
	}

	if _, err := h.DB.Exec(`
		INSERT INTO post_likes (user_id, post_id, value)
		VALUES (1, 1, 1)
	`); err != nil {
		t.Fatalf("insert like: %v", err)
	}

	posts, err := h.GetAnyPosts(1)
	if err != nil {
		t.Fatalf("GetAnyPosts(1) returned error: %v", err)
	}

	if len(posts) != 1 {
		t.Fatalf("expected 1 post, got %d", len(posts))
	}

	post := posts[0]
	if post.Title != "Premier post" || post.Username != "alice" {
		t.Fatalf("unexpected post data: %+v", post)
	}
	if len(post.Categorie) != 2 {
		t.Fatalf("expected 2 categories, got %v", post.Categorie)
	}
	if post.Like != 1 || post.Dislike != 0 {
		t.Fatalf("unexpected reaction counts: %+v", post)
	}

	if _, err := h.GetAnyPosts(2); err == nil {
		t.Fatal("expected missing userID error for filter 2")
	}

	if _, err := h.GetAnyPosts(4); err == nil {
		t.Fatal("expected missing categoryID error for filter 4")
	}

	if _, err := h.GetAnyPosts(99); err == nil {
		t.Fatal("expected unknown filter error")
	}
}

func TestLogoutDeletesSessionClearsCookieAndRedirects(t *testing.T) {
	h := newTestHandler(t)

	if _, err := h.DB.Exec(`
		INSERT INTO users (id, email, username, password_hash)
		VALUES (1, 'alice@example.com', 'alice', 'hash')
	`); err != nil {
		t.Fatalf("insert user: %v", err)
	}

	if _, err := h.DB.Exec(`
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES (?, ?, ?)
	`, "session-to-delete", 1, time.Now().Add(time.Hour).Format(time.RFC3339)); err != nil {
		t.Fatalf("insert session: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/logout", nil)
	req.AddCookie(&http.Cookie{Name: "session_id", Value: "session-to-delete"})
	rec := httptest.NewRecorder()

	h.Logout(rec, req)

	res := rec.Result()
	defer res.Body.Close()

	if res.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected status %d, got %d", http.StatusSeeOther, res.StatusCode)
	}

	if location := res.Header.Get("Location"); location != "/" {
		t.Fatalf("expected redirect to '/', got %q", location)
	}

	cookies := res.Cookies()
	if len(cookies) == 0 {
		t.Fatal("expected logout cookie to be set")
	}
	if cookies[0].Name != "session_id" || cookies[0].MaxAge != -1 {
		t.Fatalf("unexpected logout cookie: %+v", cookies[0])
	}

	var count int
	if err := h.DB.QueryRow(`
		SELECT COUNT(*)
		FROM sessions
		WHERE id = ?
	`, "session-to-delete").Scan(&count); err != nil {
		t.Fatalf("count session: %v", err)
	}

	if count != 0 {
		t.Fatalf("expected deleted session, found %d rows", count)
	}
}
