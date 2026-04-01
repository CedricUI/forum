package handlers

import (
	"net/http"

)

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	postID := r.FormValue("post_id")
	
	msg := r.FormValue("content")
	if msg == "" {
		http.Redirect(w, r, "/post/" + postID, http.StatusSeeOther)
		return
	}

	userID := h.GetUserFromSession(r)
	if userID.Id == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	_, err := h.DB.Exec(`
        INSERT INTO comments (post_id, user_id, content)
        VALUES (?, ?, ?)
    `, postID, userID.Id , msg)

	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur lors de la création du commentaire")
		return
	}
	http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)

}