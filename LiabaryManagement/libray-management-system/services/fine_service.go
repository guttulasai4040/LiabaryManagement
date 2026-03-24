package services

import "liabray-management-system/models"

func CreateFine(userID int, borrowID int, amount float64) (*models.Fine, error) {

	fine := models.Fine{
		UserID:   userID,
		BorrowID: borrowID,
		Amount:   amount,
		Paid:     false,
	}

	return &fine, nil
}

func PayFine(id int) error {

	return nil
}
