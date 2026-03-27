package main

import (
	"fmt"
	"net/http"
	"log"

	"forum/internal/db"
	my "forum/internal/handlers"
)

func main() {

	database, err := db.OpenDB()
	if err != nil {
        log.Fatal(err)
    }
    defer database.Close()

	db.InitDB(database)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	
	http.HandleFunc("/", my.HomeHandler)

	fmt.Println("Serveur démarré sur http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}