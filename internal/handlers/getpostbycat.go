package handlers

import (
	"forum/internal/models"
)

// GetPostsByCategory récupère les posts d'une catégorie spécifique avec leur auteur et leur catégorie.
func (h *Handler) GetPostsByCategory(category int) ([]models.Post, error) {

	rows, err := h.DB.Query(`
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
		WHERE categories.id = ?
		ORDER BY posts.created_at DESC;
	`, category)
	
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post
		err := rows.Scan(
			&post.Contenue,
			&post.CreatedAt,
			&post.UserId,
			&post.Title,
			&post.PostID,
			&post.Categorie,
			&post.Username,
			&post.Like,    // ajouté
			&post.Dislike, // ajouté
		)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}