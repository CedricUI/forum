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
	user := h.GetUserFromSession(r)

	activeCat := r.URL.Query().Get("cat")
	isLike := r.URL.Query().Get("like") 
	isWrite := r.URL.Query().Get("w")

	var posts []models.Post

	if activeCat != "" {
		Fcat, err := strconv.Atoi(activeCat)
		if err != nil {
			handleerr(w, http.StatusBadRequest, "Catégorie invalide")
			return
		}
		posts, err = h.GetPostsByCategory(Fcat)
	} else if isLike == "true" {
		posts, err = h.GetPostsByLike(user.Id)
	} else if isWrite == "true" {
		posts, err = h.GetPostsByWrite(user.Id)
	} else {
		posts, err = h.GetAllPosts()
	}
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Impossible de charger les posts")
		return
	}

	data := map[string]interface{}{
		"User":       user,
		"Categories": categories,
		"Posts":      posts,
		"ActiveCat":  activeCat,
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