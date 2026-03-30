package handlers

import (
	"html/template"
	"net/http"
)


func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        handleerr(w, 404, "Page non trouvée")
        return
    }

    data := map[string]interface{}{
       "User" : h.GetUserFromSession(r),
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
