package db

import (
	"buildtask_manager/models"
	"database/sql"
	"errors"
)

func GetUserByLogin(login string) (*models.User, error) {
	row := DB.QueryRow("SELECT id, login, password_hash, role FROM users WHERE login=$1", login)
	var u models.User
	if err := row.Scan(&u.ID, &u.Login, &u.PasswordHash, &u.Role); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("user not found")
		}
		return nil, err
	}
	return &u, nil
}

func CreateUser(u *models.User) error {
	return DB.QueryRow(
		"INSERT INTO users (login, password_hash, role) VALUES ($1,$2,$3) RETURNING id",
		u.Login, u.PasswordHash, u.Role,
	).Scan(&u.ID)
}
