Prérequis :
    Go 1.25.4
    Git

Lancer le serveur
    go run cmd/server/main.go

    http://localhost:8080

Structure
cmd/
  server/
    main.go
internal/
  db/
    db.go
  handlers/
    error.go
    finddb.go
    homepage.go
    login.go
    register.go
  models/
    err.go
templates/
  errors/
    err.html
  home.html
  login.html
  register.html
static/
  css/
database/
  schema.sql
docs/
  Commande.md
  task.md
README.md

PHASE 2

création de la page dérreure globla

pour l'utilisé appelé la fonctiond depuis un fichier dans http : handleerr(w, "numéro de l'erreur", "Commentaire")

le dossier http a été changer en handlers

PHASE 3

Création des schema sql + récupération du lien dans le main via forum/internal/db db.go

go get github.com/mattn/go-sqlite3

go mod tidy
