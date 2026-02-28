package resource

import (
	"encoding/json"
	"net/http"

	"github.com/golang-jwt/jwt/v5"
)

type Handler struct {
	Service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		Service: service,
	}
}

func (h *Handler) MeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application.json")
	claims := r.Context().Value("user").(jwt.MapClaims)

	userID := int64(claims["sub"].(float64))

	resp, err := h.Service.GetById(userID)
	if err != nil {
		if appError, ok := err.(*AppError); ok {
			writeError(w, appError.Code, appError.Message)
			return
		}

		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	json.NewEncoder(w).Encode(resp)
}
