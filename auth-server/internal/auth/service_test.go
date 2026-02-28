package auth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"golang.org/x/crypto/bcrypt"

	"rmah/auth-server/internal/auth"
)

func generateTestPrivateKey() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 2048)
}

func TestService_Login_Success(t *testing.T) {
	db, mock, _ := sqlmock.New()
	defer db.Close()

	password := "admin123"
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	rows := sqlmock.NewRows([]string{"id", "password_hash", "is_active"}).AddRow(1, string(hash), true)
	mock.ExpectQuery("SELECT id, password_hash, is_active FROM users WHERE username = \\$1").
		WithArgs("admin").
		WillReturnRows(rows)

	privKey, _ := generateTestPrivateKey()
	service := auth.NewService(db, privKey)

	req := auth.LoginRequest{
		Username: "admin",
		Password: "admin123",
	}

	token, err := service.Login(req)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if token == "" {
		t.Fatalf("Expected token, got empty string")
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("Unfulfilled expectations: %v", err)
	}
}
