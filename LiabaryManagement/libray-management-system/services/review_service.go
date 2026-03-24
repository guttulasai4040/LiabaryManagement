package services

import "liabray-management-system/models"

func CreateReview(review models.Review) (*models.Review, error) {

	return &review, nil
}

func GetReviewsByBook(bookID int) ([]models.Review, error) {

	var reviews []models.Review

	return reviews, nil
}
