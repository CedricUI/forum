package handlers

import(
	"forum/internal/models"
)

// GetAllCategories récupère toutes les catégories en base pour l'affichage.
func (h *Handler) GetAllCategories() ([]models.Category, error) {

	rows, err := h.DB.Query(`SELECT id, name FROM categories`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.Category

	for rows.Next() {
		var cat models.Category
		if err := rows.Scan(&cat.ID, &cat.Name); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}

	return categories, nil
}