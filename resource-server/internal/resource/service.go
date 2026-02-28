package resource

import (
	"database/sql"
	"errors"
	"log"
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{
		db: db,
	}
}

type AppError struct {
	Code    int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code int, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

func (s *Service) GetById(id int64) (*MeResponse, error) {
	var resp MeResponse

	log.Printf("Querying person user_id=%d\n", id)

	err := s.db.QueryRow(
		`SELECT first_name, last_name, birth_date, phone, address 
		FROM person 
		WHERE user_id=$1`,
		id,
	).Scan(
		&resp.FirstName,
		&resp.LastName,
		&resp.BirthDate,
		&resp.Phone,
		&resp.Address,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}

		log.Printf("GetById error: %v\n", err.Error())
		return nil, NewAppError(500, "Database error")
	}

	return &resp, nil
}
