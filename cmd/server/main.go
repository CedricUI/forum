package main

import (
	"fmt"
	"net/http"
)

func main() {
	// mettre ca dans le header de homme.html : <link rel="stylesheet" href="/static/css/style.css">
	// pour lier le css au html
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	//http.HandleFunc("/", homeHandler)

	fmt.Println("Serveur démarré sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}