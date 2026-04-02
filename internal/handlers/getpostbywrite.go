package handlers

import (
    "forum/internal/models"
	"fmt"
)

func (h *Handler) GetPostsByWrite(userID int) ([]models.Post, error) {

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
        LEFT JOIN post_likes ON post_likes.post_id = posts.id

        WHERE posts.user_id = ?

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
			&post.PostID,     // posts.id
			&post.Title,      // posts.title
			&post.Contenue,   // posts.content
			&post.CreatedAt,  // posts.created_at

			&post.UserId,     // users.id
			&post.Username,   // users.username

			&post.Categorie,  // categories.name

			&post.Like,       // likes
			&post.Dislike,    // dislikes
		)

		if err != nil {
			fmt.Println("planteici")
			return nil, err
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}