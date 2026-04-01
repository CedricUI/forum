Anthony[]
Charles()

PHASE 1

    main.go [X] (ouvrir le server + créer la route "/")

    Homepage (X) (créer un premier visuelle simple de la page d'acceuil + ajouter le boutton : "Se connecter") html : /templates fonction HomePage : /internal/http

PHASE 2

    err.go [X] (contient une fonction qui permet de redirect l'utilisateur vers une page d'erreur)

    err.html (X) (faire un template html qui prend 2 variables : num (404) commentaire) /templates

PHASE 3

    Création des tables [X] (dans schema.sql)

    Création de la database [X] (faire une fonction qui retourn le lien vers la base de donné)

    Initialisé la Base de données (X) (récupéré le contenu de schema.sql et l'executé dans forum.db) /internal /db

PHASE 4

    créer la page Register (X) (balise a => /Register) /templates

    gérer le backend de Register (X) (HandleFunc /Register ... dans le main puis créer le dossier register.go) /internal /http

    créer la page Login [X]

    géré le backend de Login [X]

    Géré l'Auth [X] (session + cookie)

PHASE 5

    Création de la page post [X] /template

    Post.go (X) (faire en sorte que le bouton + envoie a la page Login si l'utilisateur n'est pas co)

    créer la page Post [X]

    Catégorie [X] (Ajouté la possibilité de créer un post dans la page html) /template post.html

    Catégorie.go [X]  ( faire le backend h.DB.Exec(``)... ) /internal /catégories

    Commentaire ( ) (dans la page post ajouter la partie commentaire front et back) /internal /http

PHASE 6

    Like Post [ ]

    Like Com ( ) (ajouter un boutton like et créer une table comment) /internal categories.go

PHASE 7 

    filtre ( )

PHASE 8

    test [ ]

PHASE 9

    docker ( )