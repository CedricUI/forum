package http

import (
	"net/http"
	"html/template"
	"forum/internal/models"
)

func handleerr(w http.ResponseWriter, ernbr int, ermsg string) {
	data := models.Dataerr {
		Nbr: ernbr,
		Msg: ermsg,
	}

    tmpl, err := template.ParseFiles("./templates/err.html")
    if err != nil {
        http.Error(w, "Erreur de template", http.StatusInternalServerError)
        return
    }
    if err := tmpl.Execute(w, data); err != nil {
        http.Error(w, "Erreur lors du rendu", http.StatusInternalServerError)
        return
    }
}