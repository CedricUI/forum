package handlers

import (
	"net/http"
	"html/template"
	"golang.org/x/crypto/bcrypt"
	"forum/internal/models"

)

func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request){

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	data := models.LoginDataPage{}

	if r.Method == http.MethodPost {

		log := true

		email := r.FormValue("email")
		password := r.FormValue("password")

		var enteremail string
		var enterpassword string


		err := h.DB.QueryRow(`
			SELECT email, password_hash FROM users WHERE email = ?
		`, email).Scan(&enteremail, &enterpassword)

		if err != nil {
			data.Mail = "c'est quoi ton email de merde"
			log = false
		}

		if bcrypt.CompareHashAndPassword([]byte(enterpassword), []byte(password)) != nil {
			data.Mdp = "Bien jouer t'as foiré le mot de passe conard"
			log = false
		}

		if log {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

	}

	h.executetemplate(w, data)

}

func (h *Handler) executetemplate(w http.ResponseWriter, data models.LoginDataPage, ){

	tmpl, err := template.ParseFiles("./templates/login.html")
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur de template")
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur lors du rendu")
		return
	}
}