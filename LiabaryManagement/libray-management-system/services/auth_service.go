package services

import (
	"errors"
	"liabray-management-system/models"
)

func RegisterUser(user models.User) (*models.User, error) {

	// business logic
	if user.Email == "" {
		return nil, errors.New("email required")
	}

	// later call repository

	return &user, nil
}

func LoginUser(email string, password string) (string, error) {

	// verify user
	// check password
	// generate JWT

	token := "jwt-token"

	return token, nil
}
