package repository

import (
	"database/sql"

	"order-management-system/internal/models"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		DB: db,
	}
}

func (r *UserRepository) Create(user *models.User) error {

	query := `
		INSERT INTO users(username, password)
		VALUES($1, $2)
	`

	_, err := r.DB.Exec(
		query,
		user.Username,
		user.Password,
	)

	return err
}

func (r *UserRepository) GetByUsername(username string) (*models.User, error) {

	query := `
		SELECT id, username, password
		FROM users
		WHERE username = $1
	`

	var user models.User

	err := r.DB.QueryRow(
		query,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.Password,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
