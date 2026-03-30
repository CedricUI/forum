package handlers

import (
	"fmt"
	"net/http"
	"forum/internal/models"
)



func (h *Handler) Createpost(w http.ResponseWriter, r *http.Request, categorie models.Post) {

	if r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}


	if categorie.Addcategorie != "" {
		catErr := h.InsertCategorie(categorie.Addcategorie)
		if catErr != nil {
			fmt.Println("la categorie existe deja")
		}
	}

}

func (h *Handler) InsertCategorie(categorie string) error {

	_, err := h.DB.Exec(
		`INSERT INTO categories (name)
		VALUES (?)`,
		categorie,
	)
	if err != nil {
		return err
	}

	return nil
}

