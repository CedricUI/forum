package handlers

import (
    "forum/internal/models"
)

func (h *Handler) GetPostsByLike(userID int) ([]models.Post, error) {

    rows, err := h.DB.Query(`
        SELECT 
            posts.id AS post_id,
            posts.title,
            posts.content,
            posts.created_at,
            
            users.id AS user_id,
            users.username,
            
            IFNULL(GROUP_CONCAT(DISTINCT categories.name), '') AS categories,
            
            IFNULL(SUM(CASE WHEN post_likes.value = 1 THEN 1 ELSE 0 END), 0) AS likes,
            IFNULL(SUM(CASE WHEN post_likes.value = -1 THEN 1 ELSE 0 END), 0) AS dislikes

        FROM posts
        JOIN users ON posts.user_id = users.id
        LEFT JOIN post_categories ON posts.id = post_categories.post_id
        LEFT JOIN categories ON post_categories.category_id = categories.id

        JOIN post_likes ON post_likes.post_id = posts.id
            AND post_likes.value = 1
            AND post_likes.user_id = ?

        GROUP BY posts.id
        ORDER BY posts.created_at DESC;
    `, userID)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var posts []models.Post

	for rows.Next() {
		var post models.Post
		err := rows.Scan(
			&post.PostID,
			&post.Title,
			&post.Contenue,
			&post.CreatedAt,
			&post.UserId,
			&post.Username,
			&post.Categorie,
			&post.Like,
			&post.Dislike,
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