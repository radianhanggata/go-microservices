package auth

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

func Seed(db *sql.DB) error {
	const (
		username = "admin"
		password = "admin123"
	)

	var id int64
	err := db.QueryRow(
		"SELECT id FROM users WHERE username = $1",
		username,
	).Scan(&id)

	if err == nil {
		return nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	_, err = db.Exec(
		`INSERT INTO users (username, password_hash)
		 VALUES ($1, $2)`,
		username,
		string(hash),
	)

	return err
}
