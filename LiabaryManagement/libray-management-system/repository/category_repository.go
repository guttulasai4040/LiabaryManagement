package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateCategory(c models.Category) error {

	query := `
	INSERT INTO categories (name)
	VALUES ($1)
	`

	_, err := config.DB.Exec(query, c.Name)

	return err
}
