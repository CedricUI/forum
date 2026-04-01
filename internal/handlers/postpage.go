package handlers

import(
	"net/http"
	"strings"
	"strconv"
	"html/template"
	"forum/internal/models"
    "time"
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
            categories.name,
            users.username,

            -- Nombre de likes
            (SELECT COUNT(*) FROM post_likes 
            WHERE post_likes.post_id = posts.id AND value = 1) AS like_count,

            -- Nombre de dislikes
            (SELECT COUNT(*) FROM post_likes 
            WHERE post_likes.post_id = posts.id AND value = -1) AS dislike_count

        FROM posts
        JOIN users ON posts.user_id = users.id
        JOIN post_categories ON posts.id = post_categories.post_id
        JOIN categories ON post_categories.category_id = categories.id
        WHERE posts.id = ?
        LIMIT 1;
    `

    err := h.DB.QueryRow(query, id).Scan(
        &post.Contenue,
        &post.CreatedAt,
        &post.UserId,
        &post.Title,
        &post.PostID,
        &post.Categorie,
        &post.Username,
        &post.Like,
        &post.Dislike,
    )

    if err != nil {
        return post, err
    }

    return post, nil
}

func (h *Handler) GetCommByID(id int) ([]models.Comment, error) {

	commentsRows, err := h.DB.Query(`
		SELECT comments.id, comments.content, comments.created_at, users.username
		FROM comments
		JOIN users ON comments.user_id = users.id
		WHERE comments.post_id = ?
		ORDER BY comments.created_at ASC
	`, id)

	if err != nil {
		return nil, err
	}
	defer commentsRows.Close()

	var allcom []models.Comment

	for commentsRows.Next() {
		var com models.Comment
		var rawDate string

		err = commentsRows.Scan(
			&com.Commentid,
			&com.Msg,
			&rawDate,
			&com.User,
		)
		if err != nil {
			return nil, err
		}

		t, err := time.Parse(time.RFC3339, rawDate)
		if err != nil {
			com.Date = rawDate
		} else {
			com.Date = t.Format("02/01/2006 15:04")
		}

		allcom = append(allcom, com)
	}
	return allcom, nil
}
