package handlers

import (
	"net/http"
	"html/template"
	"golang.org/x/crypto/bcrypt"
	"fmt"
	//"forum/internal/models"

)

func (h *Handler) HandleLogin(w http.ResponseWriter, r *http.Request){

	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	if r.Method == http.MethodPost {
		email := r.FormValue("email")
		password := r.FormValue("password")

		var enteremail string
		var enterpassword string


		err := h.DB.QueryRow(`
			SELECT email, password_hash FROM users WHERE email = ?
		`, email).Scan(&enteremail, &enterpassword)

		if err != nil {
			fmt.Println("c qw ton email de con")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if bcrypt.CompareHashAndPassword([]byte(enterpassword), []byte(password)) != nil {
			fmt.Println("Mauvais mdp fdp")
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
	}

	tmpl, err := template.ParseFiles("./templates/Login.html")
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur de template")
		return
	}

	if err := tmpl.Execute(w, nil); err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur lors du rendu")
		return
	}
}