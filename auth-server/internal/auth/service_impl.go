package auth

import (
	"crypto/rsa"
	"database/sql"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	db         *sql.DB
	privateKey *rsa.PrivateKey
}

func NewService(db *sql.DB, privateKey *rsa.PrivateKey) *Service {
	return &Service{
		db:         db,
		privateKey: privateKey,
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

func (s *Service) Login(req LoginRequest) (string, error) {
	var (
		userID       int64
		passwordHash string
		isActive     bool
	)

	err := s.db.QueryRow(
		`SELECT id, password_hash, is_active 
		FROM users 
		WHERE username = $1`,
		req.Username,
	).Scan(&userID, &passwordHash, &isActive)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", NewAppError(401, "Username not found")
		}

		return "", NewAppError(500, "Database error")
	}

	if !isActive {
		return "", NewAppError(403, "User is disabled")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password)); err != nil {
		return "", NewAppError(401, "Invalid credentials")
	}

	claims := jwt.MapClaims{
		"sub":      userID,
		"username": req.Username,
		"exp":      time.Now().Add(1 * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signedToken, err := token.SignedString(s.privateKey)
	if err != nil {
		return "", NewAppError(500, "Error signing JWT")
	}

	return signedToken, nil
}
