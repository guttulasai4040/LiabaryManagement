package services

import "liabray-management-system/models"

func CreateBook(book models.Book) (*models.Book, error) {

	return &book, nil
}

func GetBooks() ([]models.Book, error) {

	var books []models.Book

	return books, nil
}

func GetBookByID(id int) (*models.Book, error) {

	book := models.Book{}

	return &book, nil
}

func UpdateBook(book models.Book) error {

	return nil
}

func DeleteBook(id int) error {

	return nil
}
