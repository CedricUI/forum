package handlers

import (
	"errors"
	"html/template"
	"net/http"
	"net/mail"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type RegisterDataPage struct {
	User string
	Mail string
	Mdp  string
}

// HandleRegister affiche le formulaire, valide les champs et créé le compte utilisateur.
func (h *Handler) HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		handleerr(w, http.StatusMethodNotAllowed, "Méthode non autorisée")
		return
	}

	data := RegisterDataPage{}

	if r.Method == http.MethodPost {
		verif := true

		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		if username == "" {
			data.User = "Rentrez un pseudo valide"
			verif = false
		}

		if email == "" {
			data.Mail = "Rentrez un mail valide"
			verif = false
		} else {
			if _, err := mail.ParseAddress(email); err != nil {
				data.Mail = "Conais pas cette abrutis"
				verif = false
			}
		}

		if password == "" {
			data.Mdp = "Rentrez un mot de passe valide"
			verif = false
		} else if password != confirmPassword {
			data.Mdp = "Mot de passe non identique"
			verif = false
		}

		if verif {
			insertUserErr := h.InsertUser(username, email, password)
			if insertUserErr != nil {
				if insertUserErr.Error() == "email_exists" {
					data.Mail = "Email déjà utilisé"
				} else if insertUserErr.Error() == "username_exists" {
					data.User = "Username déjà utilisé"
				} else {
					handleerr(w, http.StatusInternalServerError, "Erreur lors de l'inscription")
					return
				}
			} else {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
		}
	}

	tmpl, err := template.ParseFiles("./templates/register.html")
	if err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur de template")
		return
	}

	if err := tmpl.Execute(w, data); err != nil {
		handleerr(w, http.StatusInternalServerError, "Erreur lors du rendu")
		return
	}
}

// InsertUser crypte le mot de passe puis insère un nouvel utilisateur en base.
func (h *Handler) InsertUser(username, email, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = h.DB.Exec(
		`INSERT INTO users (email, username, password_hash)
		VALUES (?, ?, ?)`,
		email, username, string(hashed),
	)
	if err != nil {
		if strings.Contains(err.Error(), "users.email") {
			return errors.New("email_exists")
		}
		if strings.Contains(err.Error(), "users.username") {
			return errors.New("username_exists")
		}
		return err
	}

	return nil
}