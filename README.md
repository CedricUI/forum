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
  http/
    error.go
    homepage.go
  models/
    err.go
templates/
  errors/
  home.html
static/
  css/
database/
docs/
  Commande.md
  task.md
README.md

PHASE 2

création de la page dérreure globla

pour l'utilisé appelé la fonctiond depuis un fichier dans http : handleerr(w, "numéro de l'erreur", "Commentaire")