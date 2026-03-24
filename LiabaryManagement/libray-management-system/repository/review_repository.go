package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateReview(r models.Review) error {

	query := `
	INSERT INTO reviews (user_id,book_id,rating,comment)
	VALUES ($1,$2,$3,$4)
	`

	_, err := config.DB.Exec(
		query,
		r.UserID,
		r.BookID,
		r.Rating,
		r.Comment,
	)

	return err
}
