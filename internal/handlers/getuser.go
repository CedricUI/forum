package handlers

import (
	"net/http"
	"forum/internal/models"
	"time"
)

// GetUserFromSession retourne l'utilisateur associé au cookie de session valide.
func (h *Handler)GetUserFromSession( r *http.Request) *models.User {

	cookie, err := r.Cookie("session_id")
    if err != nil {
        return nil
    }

	var userID int
    var expires string

	err = h.DB.QueryRow(`
        SELECT user_id, expires_at FROM sessions WHERE id = ?
    `, cookie.Value).Scan(&userID, &expires)
	if err != nil {
        return nil
    }

	exp, _ := time.Parse(time.RFC3339, expires)
    if time.Now().After(exp) {
        return nil
    }

	var user models.User

    user.Id = userID

    err = h.DB.QueryRow(`
        SELECT username FROM users WHERE id = ?
    `, userID).Scan(&user.Username)

	if err != nil {
        return nil
    }

    return &user
}