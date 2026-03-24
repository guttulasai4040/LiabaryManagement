package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateBook(book models.Book) error {

	query := `
	INSERT INTO books
	(title, author_id, category_id, isbn, total_copies, available_copies)
	VALUES ($1,$2,$3,$4,$5,$6)
	`

	_, err := config.DB.Exec(
		query,
		book.Title,
		book.AuthorID,
		book.CategoryID,
		book.ISBN,
		book.TotalCopies,
		book.AvailableCopies,
	)

	return err
}

func GetBooks() ([]models.Book, error) {

	rows, err := config.DB.Query(`
	SELECT id,title,author_id,category_id,isbn,total_copies,available_copies
	FROM books
	`)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var books []models.Book

	for rows.Next() {

		var b models.Book

		err := rows.Scan(
			&b.ID,
			&b.Title,
			&b.AuthorID,
			&b.CategoryID,
			&b.ISBN,
			&b.TotalCopies,
			&b.AvailableCopies,
		)

		if err != nil {
			return nil, err
		}

		books = append(books, b)
	}

	return books, nil
}
