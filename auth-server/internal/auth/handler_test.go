package auth_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"rmah/auth-server/internal/auth"
)

type ServiceMock struct{}

func (s *ServiceMock) Login(req auth.LoginRequest) (string, error) {
	return "mocked-token", nil
}

func TestHandler_Login(t *testing.T) {
	service := &ServiceMock{}
	handler := auth.NewHandler(service)

	loginRequest := auth.LoginRequest{
		Username: "admin",
		Password: "admin123",
	}

	body, _ := json.Marshal(loginRequest)
	req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewReader(body))
	w := httptest.NewRecorder()

	handler.Login(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected 200 OK, got %d", resp.StatusCode)
	}
}
