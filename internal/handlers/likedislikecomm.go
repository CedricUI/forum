package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) ReactComm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/comm/react/")
	commID, err := strconv.Atoi(idStr)
	if err != nil {
		handleerr(w, http.StatusBadRequest, "ID invalide")
		return
	}

	user := h.GetUserFromSession(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	valueStr := r.URL.Query().Get("value")
	value, err := strconv.Atoi(valueStr)
	if err != nil || (value != 1 && value != -1) {
		handleerr(w, http.StatusBadRequest, "Valeur invalide")
		return
	}

	var existingValue int
	err = h.DB.QueryRow(`
		SELECT value
		FROM comment_likes
		WHERE user_id = ? AND comment_id = ?
	`, user.Id, commID).Scan(&existingValue)

	switch {
	case err == sql.ErrNoRows:
		_, err = h.DB.Exec(`
			INSERT INTO comment_likes (user_id, comment_id, value)
			VALUES (?, ?, ?)
		`, user.Id, commID, value)

	case err != nil:
		handleerr(w, http.StatusInternalServerError, "Erreur lors de la vérification de la réaction")
		return

	case existingValue == value:
		_, err = h.DB.Exec(`
			DELETE FROM comment_likes
			WHERE user_id = ? AND comment_id = ?
		`, user.Id, commID)

	default:
		_, err = h.DB.Exec(`
			UPDATE comment_likes
			SET value = ?
			WHERE user_id = ? AND comment_id = ?
		`, value, user.Id, commID)
	}

	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur lors de la réaction")
		return
	}

	var postID int
	err = h.DB.QueryRow(`
		SELECT post_id
		FROM comments
		WHERE id = ?
	`, commID).Scan(&postID)
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Impossible de retrouver le post du commentaire")
		return
	}

	http.Redirect(w, r, "/post/"+strconv.Itoa(postID), http.StatusSeeOther)
}