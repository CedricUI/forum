package handlers

import (
	"database/sql"
)

type Handler struct {
	DB *sql.DB
}

// NewHandlers créé une instance de Handler partageant la connexion a la base.
func NewHandlers(db *sql.DB) *Handler {
	return &Handler{
		DB: db,
	}
}