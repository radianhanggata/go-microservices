package resource

import (
	"encoding/json"
	"net/http"
)

func writeError(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	resp := ErrorResponse{Message: message}
	json.NewEncoder(w).Encode(resp)
}
