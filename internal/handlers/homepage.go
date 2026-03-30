package handlers

import (
	"html/template"
	"net/http"
    "forum/internal/models"
)


func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        handleerr(w, 404, "Page non trouvée")
        return
    }

    if r.Method == http.MethodPost {
        category := models.Post {
            Addcategorie : r.FormValue("addcategory"),
            Categorie : r.FormValue("category"),
            Title : r.FormValue("title"),
            Contenue : r.FormValue("content"),
        }
        h.Createpost(w, r, category)
	}

    categories, err := h.GetAllCategories()
    if err != nil {
        handleerr(w, 500, "Impossible de charger les catégories")
        return
    }

    data := map[string]interface{}{
       "User" : h.GetUserFromSession(r),
       "Categories": categories,
    }

    tmpl, err := template.ParseFiles("./templates/home.html")
    if err != nil {
        handleerr(w, 500, "Erreur de template")
        return
    }
    if err := tmpl.Execute(w, data); err != nil {
        handleerr(w, 500, "Erreur lors du rendu")
        return
    }
}
