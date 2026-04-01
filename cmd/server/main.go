package main

import (
	"fmt"
	"net/http"
	"log"
	"forum/internal/db"
	my "forum/internal/handlers"
)

// main initialise la base, configure les routes HTTP et lance le serveur web.
func main() {

	database, err := db.OpenDB()
	if err != nil {
        log.Fatal(err)
    }
    defer database.Close()

	db.InitDB(database)
	
	handlers := my.NewHandlers(database)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/register", handlers.HandleRegister)
	http.HandleFunc("/login", handlers.HandleLogin)
	http.HandleFunc("/logout", handlers.Logout)
	http.HandleFunc("/post/", handlers.ShowPostHandler)
	http.HandleFunc("/delete-post", handlers.DeletePostHandler)
	http.HandleFunc("/comment", handlers.CreateComment)
	http.HandleFunc("/post/react/", handlers.ReactPost)
	http.HandleFunc("/comm/react/", handlers.ReactComm)
	

	fmt.Println("Serveur démarré sur l'adresse http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}