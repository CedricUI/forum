package handlers

import (
	"net/http"
	"html/template"
	"golang.org/x/crypto/bcrypt"
	"forum/internal/models"
	"time"
	"github.com/google/uuid"

)

// HandleLogin affiche le formulaire, vérifie les identifiants et créé la session.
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
		var enterpassword string
		var userID int

		err := h.DB.QueryRow(`
			SELECT id, password_hash  FROM users WHERE email = ?
		`, email).Scan(&userID, &enterpassword)

		if err != nil {
			data.Mail = "c'est quoi ton email de merde"
			log = false
		}

		if bcrypt.CompareHashAndPassword([]byte(enterpassword), []byte(password)) != nil {
			data.Mdp = "Bien jouer t'as foiré le mot de passe conard"
			log = false
		}


		if log {

			sessionID := uuid.New().String()
			expires := time.Now().Add(24 * time.Hour)

			http.SetCookie(w, &http.Cookie{
			Name:     "session_id",
			Value:    sessionID,
			Expires:  expires,
			HttpOnly: true,
			Path:     "/",
    		})

			_, err = h.DB.Exec(`
        	INSERT INTO sessions (id, user_id, expires_at)
        	VALUES (?, ?, ?)
    		`, sessionID, userID, expires)

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

	}

	h.executetemplate(w, data)

}

// executetemplate rend la page de connexion avec les messages de validation.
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