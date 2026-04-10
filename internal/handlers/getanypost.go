package handlers

import (
	"fmt"
	"forum/internal/models"
	"strings"
)

var (
	allpost = `
		SELECT 
			posts.content,
			posts.created_at,
			posts.user_id,
			posts.title,
			posts.id,
			IFNULL(GROUP_CONCAT(DISTINCT categories.name), '') AS categories,
			users.username,
			(SELECT COUNT(*) FROM post_likes 
				WHERE post_likes.post_id = posts.id AND value = 1) AS like_count,
			(SELECT COUNT(*) FROM post_likes 
				WHERE post_likes.post_id = posts.id AND value = -1) AS dislike_count
		FROM posts
		JOIN users ON posts.user_id = users.id
		LEFT JOIN post_categories ON posts.id = post_categories.post_id
		LEFT JOIN categories ON post_categories.category_id = categories.id
		GROUP BY posts.id
		ORDER BY posts.created_at DESC;
`

	bylike = `
		SELECT 
			posts.content,
			posts.created_at,
			posts.user_id,
			posts.title,
			posts.id,
			IFNULL(GROUP_CONCAT(DISTINCT categories.name), '') AS categories,
			users.username,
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
`

	bywrite = `
		SELECT 
			posts.content,
			posts.created_at,
			posts.user_id,
			posts.title,
			posts.id,
			IFNULL(GROUP_CONCAT(DISTINCT categories.name), '') AS categories,
			users.username,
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
	`

	cat = `
		SELECT 
			posts.content,
			posts.created_at,
			posts.user_id,
			posts.title,
			posts.id,
			IFNULL(GROUP_CONCAT(DISTINCT categories.name), '') AS categories,
			users.username,
			(SELECT COUNT(*) FROM post_likes 
				WHERE post_likes.post_id = posts.id AND value = 1) AS like_count,
			(SELECT COUNT(*) FROM post_likes 
				WHERE post_likes.post_id = posts.id AND value = -1) AS dislike_count
		FROM posts
		JOIN users ON posts.user_id = users.id
		JOIN post_categories pc_filter ON posts.id = pc_filter.post_id
		JOIN categories c_filter ON pc_filter.category_id = c_filter.id
		LEFT JOIN post_categories ON posts.id = post_categories.post_id
		LEFT JOIN categories ON post_categories.category_id = categories.id
		WHERE c_filter.id = ?
		GROUP BY posts.id
		ORDER BY posts.created_at DESC;
	`
)

// GetAnyPosts récupère les posts selon le filtre :
// 1 = tous les posts
// 2 = posts likés par l'utilisateur (arg = userID)
// 3 = posts écrits par l'utilisateur (arg = userID)
func (h *Handler) GetAnyPosts(filter int, arg ...interface{}) ([]models.Post, error) {

	var query string

	switch filter {
	case 1:
		query = allpost
	case 2:
		if len(arg) == 0 {
			return nil, fmt.Errorf("filter 2 requires a userID argument")
		}
		query = bylike
	case 3:
		if len(arg) == 0 {
			return nil, fmt.Errorf("filter 3 requires a userID argument")
		}
		query = bywrite
	case 4:
		if len(arg) == 0 {
			return nil, fmt.Errorf("filter 4 requires a categoryID argument")
		}
		query = cat
	default:
		return nil, fmt.Errorf("unknown filter: %d", filter)
	}

	rows, err := h.DB.Query(query, arg...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var post models.Post
		var cats string

		err := rows.Scan(
			&post.Contenue,
			&post.CreatedAt,
			&post.UserId,
			&post.Title,
			&post.PostID,
			&cats,
			&post.Username,
			&post.Like,
			&post.Dislike,
		)
		if err != nil {
			fmt.Println("ici")
			return nil, err
		}

		if cats != "" {
			post.Categorie = strings.Split(cats, ",")
		} else {
			post.Categorie = []string{}
		}

		posts = append(posts, post)
	}


	if err := rows.Err(); err != nil {
		return nil, err
	}
	return posts, nil
}