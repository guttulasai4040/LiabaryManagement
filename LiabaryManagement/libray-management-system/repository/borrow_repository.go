package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateBorrow(b models.Borrow) error {

	query := `
	INSERT INTO borrow_records
	(user_id,book_id,borrow_date,due_date,status)
	VALUES ($1,$2,$3,$4,$5)
	`

	_, err := config.DB.Exec(
		query,
		b.UserID,
		b.BookID,
		b.BorrowDate,
		b.Status,
	)

	return err
}

func UpdateReturnDate(borrowID int) error {

	query := `
	UPDATE borrow_records
	SET return_date = NOW(), status='returned'
	WHERE id=$1
	`

	_, err := config.DB.Exec(query, borrowID)

	return err
}
