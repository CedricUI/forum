initialisé une table 

    CREATE TABLE IF NOT EXISTS sessions (
        id TEXT PRIMARY KEY,
        user_id INTEGER NOT NULL,
        expires_at DATETIME NOT NULL UNIQUE,
        FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
    );




Créer une table ( != d'initialisé une table)
    _, err = h.DB.Exec(`
        INSERT INTO comment_likes (user_id, comment_id, value)
        VALUES (?, ?, -1)
        ON CONFLICT(user_id, comment_id) DO UPDATE SET value = -1
    `, user.ID, commentID)

h = import
DB = lien vers forum.db




Récupérer des donné dans une table

        err = h.DB.QueryRow(`
            SELECT user_id, expires_at FROM sessions WHERE id = ?
        `, cookie.Value).Scan(&userID, &expires)




Récupérer des donné dans plusieurs table

    rows, err := h.DB.Query(`SELECT id, name FROM categories ORDER BY name`)





Récupérer des donné dans deux tables lié par des keys 

    commentsRows, _ := h.DB.Query(`
        SELECT comments.id, comments.content, comments.created_at, users.username
        FROM comments
        JOIN users ON comments.user_id = users.id
        WHERE comments.post_id = ?
        ORDER BY comments.created_at ASC
    `, id)




Compter le nombre de table qui correspond a ce qu'on cherche

    h.DB.QueryRow(`SELECT COUNT(*) FROM post_likes WHERE post_id = ? AND value = 1`, id).Scan(&likes)




Suprimer une table
    _, err = h.DB.Exec(`
        DELETE FROM comment_likes WHERE user_id = ? AND comment_id = ?
    `, user.ID, commentID)