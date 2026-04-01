package handlers

import (
    "bytes"
    "net/http"
    "html/template"
    "forum/internal/models"
)

// handleerr construit puis affiche la page d'erreur avec le statut HTTP fourni.
func handleerr(w http.ResponseWriter, ernbr int, ermsg string) {
    data := models.Dataerr{
        Nbr: ernbr,
        Msg: ermsg,
    }

    tmpl, err := template.ParseFiles("./templates/errors/err.html")
    if err != nil {
        http.Error(w, "Erreur de template", http.StatusInternalServerError)
        return
    }

    var buf bytes.Buffer
    if err := tmpl.Execute(&buf, data); err != nil {
        http.Error(w, "Erreur lors du rendu", http.StatusInternalServerError)
        return
    }

    w.WriteHeader(ernbr)
    buf.WriteTo(w)
}
