package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateAuthor(a models.Author) error {

	query := `
	INSERT INTO authors (name, bio)
	VALUES ($1, $2)
	`

	_, err := config.DB.Exec(query, a.Name, a.Bio)

	return err
}
