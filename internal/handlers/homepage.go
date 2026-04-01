package handlers

import (
	"html/template"
	"net/http"
	"strconv"
	"forum/internal/models"
)

// HomeHandler gère la page d'accueil, la création de post et le rendu des données.
func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		handleerr(w, http.StatusNotFound, "Page non trouvée")
		return
	}

	if r.Method == http.MethodPost {
		post := models.Post{
			Addcategorie: r.FormValue("addcategory"),
			Categorie:    r.FormValue("category"),
			Title:        r.FormValue("title"),
			Contenue:     r.FormValue("content"),
		}

		h.Createpost(w, r, post)
		return
	}

	if r.Method != http.MethodGet {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	categories, err := h.GetAllCategories()
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Impossible de charger les catégories")
		return
	}

	FcatStr := r.URL.Query().Get("cat")

	var posts []models.Post

	if FcatStr != "" {
		Fcat, err := strconv.Atoi(FcatStr)
		if err != nil {
			handleerr(w, http.StatusBadRequest, "Catégorie invalide")
			return
		} else {
			posts, err = h.GetPostsByCategory(Fcat)
		}
	} else {
		posts, err = h.GetAllPosts()
	}

	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Impossible de charger les posts")
		return
	}

	data := map[string]interface{}{
		"User":       h.GetUserFromSession(r),
		"Categories": categories,
		"Posts":      posts,
	}

	tmpl, err := template.ParseFiles("./templates/home.html")
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur de template")
		return
	}

	err = tmpl.Execute(w, data)
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur lors du rendu")
		return
	}
}