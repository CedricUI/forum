package db

import (
	"database/sql"
	"fmt"
	"os"
)

func InitDB(database *sql.DB) {
	schema, err := os.ReadFile("database/schema.sql")
	if err != nil {
		panic(fmt.Errorf("Erreur lors de la lecture du fichier SQL: %v", err))
	}

	_, err = database.Exec(string(schema))
	if err != nil {
		panic(fmt.Errorf("Erreur lors de l'exécution du script SQL: %v", err))
	}
}
