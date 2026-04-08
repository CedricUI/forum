package handlers

import(
    "database/sql"
	"net/http"
	"strings"
	"strconv"
)

func (h *Handler) ReactPost(w http.ResponseWriter, r *http.Request) {

    if r.Method != http.MethodPost {
        handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
        return
    }

    idStr := strings.TrimPrefix(r.URL.Path, "/post/react/")
    postID, err := strconv.Atoi(idStr)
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
        SELECT value FROM post_likes
        WHERE user_id = ? AND post_id = ?
    `, user.Id, postID).Scan(&existingValue)

    if err == sql.ErrNoRows {
        _, err = h.DB.Exec(`
            INSERT INTO post_likes (user_id, post_id, value)
            VALUES (?, ?, ?)
        `, user.Id, postID, value)
    } else if existingValue == value {
        _, err = h.DB.Exec(`
            DELETE FROM post_likes
            WHERE user_id = ? AND post_id = ?
        `, user.Id, postID)
    } else {
        _, err = h.DB.Exec(`
            UPDATE post_likes
            SET value = ?
            WHERE user_id = ? AND post_id = ?
        `, value, user.Id, postID)
    }

    if err != nil {
        handleerr(w, http.StatusInternalServerError, "Erreur lors de la réaction")
        return
    }
    
    page := r.URL.Query().Get("page")
    cat := r.URL.Query().Get("cat")

    if page == "1" {
        http.Redirect(w, r, "/post/"+idStr, http.StatusSeeOther)
    } else if cat != "" {
        http.Redirect(w, r, "/?cat="+cat, http.StatusSeeOther)
    } else {
        http.Redirect(w, r, "/", http.StatusSeeOther)
    }
}
