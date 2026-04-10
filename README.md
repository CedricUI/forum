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
database/
  schema.sql
docs/
  command.md
  task.md
internal/
  db/
    db.go
    init.go
  handlers/
    addposts.go
    categories.go
    comment.go
    delposts.go
    error.go
    finddb.go
    getanypost.go
    getcomm.go
    getuser.go
    homepage.go
    likedislikepost.go
    likedislikecomm.go
    login.go
    logout.go
    postpage.go
    register.go
  models/
    category.go
    comment.go
    err.go
    logindata.go
    post.go
    user.go
static/
  css/
    style.css
  js/
    main.js
  forum_violet.svg
templates/
  errors/
    err.html
  home.html
  login.html
  post.html
  register.html
database/
  schema.sql
forum.db
go.mod
go.sum
README.md


PHASE 2

création de la page dérreure globla

pour l'utilisé appelé la fonctiond depuis un fichier dans http : handleerr(w, "numéro de l'erreur", "Commentaire")

le dossier http a été changer en handlers

PHASE 3

Création des schema sql + récupération du lien dans le main via forum/internal/db db.go

go get github.com/mattn/go-sqlite3

go mod tidy

PHASE 4

création de copmte

déconexion  

![Docker](https://upload.wikimedia.org/wikipedia/commons/4/4e/Docker_%28container_engine%29_logo.svg)
## Pour Docker

**ENV :**  
PORT=8080  
HOST=0.0.0.0  
GOLANG_VERSION=1.25.9  


**Pour lancer le programme sous Docker:** 
- Ouvrir **forum** avec le terminal.  
- Taper :  ~/forum$ `docker compose up`  
- Puis ouvrir : [http://localhost:80808](http://localhost:80808 "Forum") 

**Pour arrêter le programme sous Docker:**   
Dans votre terminal, taper : ~/forum$ `docker compose down`

**Pour supprimmer les volumes (les données) et arrêter le programme sous Docker:**   
Dans votre terminal, taper : ~/forum$ `docker compose down -v`