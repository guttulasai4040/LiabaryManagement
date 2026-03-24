package repository

import (
	"liabray-management-system/config"
	"liabray-management-system/models"
)

func CreateUser(user models.User) error {

	query := `
	INSERT INTO users (name, email, password, role)
	VALUES ($1,$2,$3,$4)
	`

	_, err := config.DB.Exec(
		query,
		user.Name,
		user.Email,
		user.Password,
		user.Role,
	)

	return err
}

func GetUsers() ([]models.User, error) {

	rows, err := config.DB.Query("SELECT id,name,email,role,created_at FROM users")

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []models.User

	for rows.Next() {

		var u models.User

		err := rows.Scan(
			&u.ID,
			&u.Name,
			&u.Email,
			&u.Role,
			&u.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, u)
	}

	return users, nil
}
