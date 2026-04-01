package handlers

import (
	"forum/internal/models"
	"time"
)

func (h *Handler) GetCommByID(id int) ([]models.Comment, error) {

	commentsRows, err := h.DB.Query(`
    SELECT 
        comments.id, 
        comments.content, 
        comments.created_at, 
        users.username,

        -- Nombre de likes du commentaire
        (SELECT COUNT(*) FROM comment_likes 
        WHERE comment_likes.comment_id = comments.id AND value = 1) AS like_count,

        -- Nombre de dislikes du commentaire
        (SELECT COUNT(*) FROM comment_likes 
        WHERE comment_likes.comment_id = comments.id AND value = -1) AS dislike_count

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
		&com.Like,
		&com.Dislike,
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
