package resource

import "time"

type ErrorResponse struct {
	Message string `json:"message"`
}

type MeResponse struct {
	FirstName string     `json:"first_name"`
	LastName  *string    `json:"last_name"`
	BirthDate *time.Time `json:"birth_date"`
	Phone     *string    `json:"phone"`
	Address   *string    `json:"address"`
}
