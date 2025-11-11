package handlers

import (
	"encoding/json"
	"net/http"
	"weather-app-go/internal/models"

	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// SetLogger allows setting a custom logrus instance for all handlers
func SetLogger(logger *logrus.Logger) {
	log = logger
}

// BaseHandler provides common utilities for all handlers
type BaseHandler struct{}

// SendJSON sends a JSON response
func (h *BaseHandler) SendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.WithError(err).Error("Failed to encode JSON response")
	}
}

// SendError sends an error response
func (h *BaseHandler) SendError(w http.ResponseWriter, status int, message string) {
	errorResp := models.ErrorResponse{
		Error:   http.StatusText(status),
		Message: message,
	}
	h.SendJSON(w, status, errorResp)
}
