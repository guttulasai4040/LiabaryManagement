package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateFine(f models.Fine) error {

	query := `
	INSERT INTO fines (user_id,borrow_id,amount,paid)
	VALUES ($1,$2,$3,$4)
	`

	_, err := config.DB.Exec(
		query,
		f.UserID,
		f.BorrowID,
		f.Amount,
		f.Paid,
	)

	return err
}
