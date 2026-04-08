package models

import "testing"

func TestUserModel(t *testing.T) {
	u := User{Username: "toto", Id: 123}
	if u.Username != "toto" || u.Id != 123 {
		t.Fatalf("User struct non initialisé correctement: %+v", u)
	}
}

func TestPostModel(t *testing.T) {
	p := Post{Title: "Titre", Contenue: "Texte", UserId: 7, Categorie: "Dev"}
	if p.Title != "Titre" || p.Contenue != "Texte" || p.UserId != 7 || p.Categorie != "Dev" {
		t.Fatalf("Post struct non initialisé correctement: %+v", p)
	}
}

func TestCommentModel(t *testing.T) {
	c := Comment{Commentid: 5, User: "bob", Msg: "Bonjour"}
	if c.Commentid != 5 || c.User != "bob" || c.Msg != "Bonjour" {
		t.Fatalf("Comment struct non initialisé correctement: %+v", c)
	}
}
