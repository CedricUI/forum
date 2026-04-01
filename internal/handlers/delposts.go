package handlers

import (
	"fmt"
	"net/http"
	"strconv"
)

// DeletePost peut supprimer un post si l'utilisateur est connecté et en est l'auteur.
func (h *Handler) DeletePost(r *http.Request, postID int) error {
	user := h.GetUserFromSession(r)
	if user == nil {
		return fmt.Errorf("vous n'êtes pas connecté")
	}

	res, err := h.DB.Exec(
		`DELETE FROM posts WHERE id = ? AND user_id = ?`,
		postID,
		user.Id,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("suppression refusée : vous n'êtes pas l'auteur du post ou le post n'existe pas")
	}

	return nil
}

// DeletePostHandler valide la requête de la suppression puis redirige vers l'accueil.
func (h *Handler) DeletePostHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	postIDStr := r.FormValue("post_id")
	if postIDStr == "" {
		handleerr(w, http.StatusBadRequest, "ID du post manquant")
		return
	}

	postID, err := strconv.Atoi(postIDStr)
	if err != nil {
		handleerr(w, http.StatusBadRequest, "ID du post invalide")
		return
	}

	err = h.DeletePost(r, postID)
	if err != nil {
		handleerr(w, http.StatusForbidden, err.Error())
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
