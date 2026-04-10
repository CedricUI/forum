package handlers

import(
	"net/http"
	"strings"
	"strconv"
	"html/template"
	"forum/internal/models"
)

// ShowPostHandler extrait l'ID depuis l'URL et affiche le post demandé.
func (h *Handler) ShowPostHandler(w http.ResponseWriter, r *http.Request) {

	idStr := strings.TrimPrefix(r.URL.Path, "/post/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}

	post, err := h.GetPostByID(id)
    
	if err != nil {
        handleerr(w, http.StatusNotFound, "Post introuvable")
		return
	}
    comm, err := h.GetCommByID(id)

    user := h.GetUserFromSession(r)

    data := map[string]interface{}{
		"Comm":         comm,
		"post":         post,
        "User":         user,
	}

	tmpl := template.Must(template.ParseFiles("templates/post.html"))
	tmpl.Execute(w, data)
}

// GetPostByID recupere un post unique avec son auteur et sa categorie.
func (h *Handler) GetPostByID(id int) (models.Post, error) {
    var post models.Post
    query := `
        SELECT 
            posts.content,
            posts.created_at,
            posts.user_id,
            posts.title,
            posts.id,
            users.username,
            (SELECT COUNT(*) FROM post_likes 
            WHERE post_likes.post_id = posts.id AND value = 1) AS like_count,
            (SELECT COUNT(*) FROM post_likes 
            WHERE post_likes.post_id = posts.id AND value = -1) AS dislike_count
        FROM posts
        JOIN users ON posts.user_id = users.id
        WHERE posts.id = ?
        LIMIT 1;
    `
    err := h.DB.QueryRow(query, id).Scan(
        &post.Contenue,
        &post.CreatedAt,
        &post.UserId,
        &post.Title,
        &post.PostID,
        &post.Username,
        &post.Like,
        &post.Dislike,
    )
    if err != nil {
        return post, err
    }

    // Récupérer les catégories séparément
    rows, err := h.DB.Query(`
        SELECT categories.name
        FROM categories
        JOIN post_categories ON categories.id = post_categories.category_id
        WHERE post_categories.post_id = ?
    `, id)
    if err != nil {
        return post, err
    }
    defer rows.Close()

    for rows.Next() {
        var catName string
        if err := rows.Scan(&catName); err != nil {
            return post, err
        }
        post.Categorie = append(post.Categorie, catName)
    }

    return post, nil
}