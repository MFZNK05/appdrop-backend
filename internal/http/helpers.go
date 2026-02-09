package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"

	"github.com/MFZNK05/appdrop-backend/internal/models"
)

// readJSON decodes the request body into the given destination.
func readJSON(r *http.Request, dest any) error {
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(dest); err != nil {
		return models.ValidationError("Invalid JSON: " + err.Error())
	}
	return nil
}

// writeJSON writes a JSON response with the given status code.
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// writeError writes a consistent error response.
func writeError(w http.ResponseWriter, err error) {
	var appErr *models.AppError
	if errors.As(err, &appErr) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(appErr.Status)
		json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]string{
				"code":    appErr.Code,
				"message": appErr.Message,
			},
		})
		return
	}

	// Unknown error → 500
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    "INTERNAL_ERROR",
			"message": "Something went wrong",
		},
	})
}

// parseUUID extracts and validates a UUID from the URL path parameter.
func parseUUID(r *http.Request, param string) (uuid.UUID, error) {
	raw := mux.Vars(r)[param]
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, models.ValidationError("Invalid UUID: " + raw)
	}
	return id, nil
}
