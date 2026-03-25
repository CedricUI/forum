package http

import (
	"html/template"
	"net/http"
)

type HomeDataPage struct {
	Test    string
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
    data := HomeDataPage {
        Test: "",
    }

    tmpl, err := template.ParseFiles("./templates/home.html")
    if err != nil {
        http.Error(w, "Erreur de template", http.StatusInternalServerError)
        return
    }
    if err := tmpl.Execute(w, data); err != nil {
        http.Error(w, "Erreur lors du rendu", http.StatusInternalServerError)
        return
    }
}
