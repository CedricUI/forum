package handlers

import (
	"html/template"
	"net/http"
)

type HomeDataPage struct {
	Test    string
}

func (h *Handler) HomeHandler(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path != "/" {
        handleerr(w, 404, "Page non trouvée")
        return
    }

    data := HomeDataPage {
        Test: "",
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
