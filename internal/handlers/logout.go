package handlers

import (
	"net/http"
)

// Logout supprime la session active, efface le cookie et redirige vers l'accueil.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
        h.DB.Exec("DELETE FROM sessions WHERE id = ?", cookie.Value)
    }

    http.SetCookie(w, &http.Cookie{
        Name:   "session_id",
        Value:  "",
        MaxAge: -1,
        Path:   "/",
    })

	http.Redirect(w, r, "/", http.StatusSeeOther)
}