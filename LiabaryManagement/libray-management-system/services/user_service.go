package services

import "liabray-management-system/models"

func GetAllUsers() ([]models.User, error) {

	var users []models.User

	return users, nil
}

func GetUserByID(id int) (*models.User, error) {

	user := models.User{}

	return &user, nil
}

func UpdateUser(user models.User) error {

	return nil
}

func DeleteUser(id int) error {

	return nil
}
