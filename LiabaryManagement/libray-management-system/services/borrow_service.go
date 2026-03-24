package services

import (
	"liabray-management-system/models"
	"time"
)

func BorrowBook(userID int, bookID int) (*models.Borrow, error) {

	// check availability
	// reduce book count

	borrow := models.Borrow{
		UserID:     userID,
		BookID:     bookID,
		BorrowDate: time.Now(),
		Status:     "borrowed",
	}

	return &borrow, nil
}

func ReturnBook(borrowID int) error {

	// update borrow record
	// increase available copies

	return nil
}
