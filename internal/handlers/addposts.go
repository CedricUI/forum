package handlers

import (
	"fmt"
	"net/http"
	"time"
	"forum/internal/models"
	"strconv"
)

// Createpost valide les donnees du formulaire puis créé un post ou une catégorie.
func (h *Handler) Createpost(w http.ResponseWriter, r *http.Request, categorie models.Post) {
    if r.Method != http.MethodPost {
        handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
        return
    }

    // Filtrer "new" de la liste des catégories
    var cleanCategories []string
    for _, cat := range categorie.Categorie {
        if cat != "new" {
            cleanCategories = append(cleanCategories, cat)
        }
    }
    categorie.Categorie = cleanCategories

    // Créer la nouvelle catégorie si demandé
    if categorie.Addcategorie != "" {
        catErr, catID := h.InsertCategorie(categorie.Addcategorie)
        if catErr != nil {
            fmt.Println("La catégorie existe déjà :", catErr)
        } else {
            // ✅ Réassigner le résultat d'append
            categorie.Categorie = append(categorie.Categorie, catID)
        }
    }

    create := true
    switch {
    case categorie.Title == "":
        create = false
    case categorie.Contenue == "":
        create = false
    case len(categorie.Categorie) == 0:
        create = false
    }

    if !create {
        http.Redirect(w, r, "/", http.StatusSeeOther)
        return
    }

    postErr, postID := h.InsertPost(r, categorie)
    if postErr != nil {
        fmt.Println("Erreur lors de la création du post :", postErr)
        handleerr(w, http.StatusInternalServerError, "Erreur lors de la création du post")
        return
    }

    http.Redirect(w, r, "/post/"+postID, http.StatusSeeOther)
}

// InsertCategorie ajoute une nouvelle catégorie dans la base.
func (h *Handler) InsertCategorie(categorie string) (error, string) {
	res, err := h.DB.Exec(
		`INSERT INTO categories (name)
		 VALUES (?)`,
		categorie,
	)
	if err != nil {
		return err, ""
	}
	categorieID, err := res.LastInsertId()
	catID:= strconv.Itoa(int(categorieID))
	if err != nil {
		return err, "" 
	}
	return nil, catID
}

// InsertPost ajoute le post en base puis l'associé à sa catégorie.
func (h *Handler) InsertPost(r *http.Request, categorie models.Post) (error, string) {
	user := h.GetUserFromSession(r)
	if user == nil {
		return fmt.Errorf("vous n'êtes pas connecté"), ""
	}

	createdAt := time.Now().Format("2006-01-02 15:04:05")

	res, err := h.DB.Exec(
		`INSERT INTO posts (user_id, title, content, created_at)
		VALUES (?, ?, ?, ?)`,
		user.Id,
		categorie.Title,
		categorie.Contenue,
		createdAt,
	)
	if err != nil {
		return err, ""
	}

	postID, err := res.LastInsertId()
	if err != nil {
		return err, ""
	}

	err = h.InsertPostCategorie(postID, categorie.Categorie)
	if err != nil {
		return err, ""
	}

	pageID := strconv.Itoa(int(postID))

	return nil, pageID
}

// InsertPostCategorie créé le lien entre un post et une catégorie.
func (h *Handler) InsertPostCategorie(postID int64, categoryID []string) error {
	for _, id := range categoryID {
		_, err := h.DB.Exec(
			`INSERT INTO post_categories (post_id, category_id)
			 VALUES (?, ?)`,
			postID, id,
		)
		if err != nil {
			return err
		}
	}

	return nil
}
