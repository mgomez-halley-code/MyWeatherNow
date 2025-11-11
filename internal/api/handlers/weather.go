package handlers

import (
	"net/http"
	"strconv"
	"weather-app-go/internal/models"

	"github.com/sirupsen/logrus"
)

// WeatherService interface defines the contract for weather service
type WeatherService interface {
	GetWeather(lat, lon float64) (*models.WeatherResponse, error)
}

// WeatherHandler handles weather-related HTTP requests
type WeatherHandler struct {
	BaseHandler
	weatherService WeatherService
}

// NewWeatherHandler creates a new weather handler
func NewWeatherHandler(weatherService WeatherService) *WeatherHandler {
	return &WeatherHandler{
		weatherService: weatherService,
	}
}

// GetWeather handles GET requests for weather data
// Accepts latitude and longitude as query parameters
func (h *WeatherHandler) GetWeather(w http.ResponseWriter, r *http.Request) {
	// Parse query parameters
	latStr := r.URL.Query().Get("latitude")
	lonStr := r.URL.Query().Get("longitude")

	if latStr == "" || lonStr == "" {
		h.SendError(w, http.StatusBadRequest, "latitude and longitude query parameters are required")
		return
	}

	// Convert to float64
	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		h.SendError(w, http.StatusBadRequest, "invalid latitude format")
		return
	}

	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		h.SendError(w, http.StatusBadRequest, "invalid longitude format")
		return
	}

	// Get weather data
	weatherData, err := h.weatherService.GetWeather(lat, lon)
	if err != nil {
		log.WithFields(logrus.Fields{
			"latitude":  lat,
			"longitude": lon,
			"error":     err.Error(),
		}).Error("Failed to retrieve weather data")
		h.SendError(w, http.StatusInternalServerError, "failed to retrieve weather data: "+err.Error())
		return
	}

	// Send response
	h.SendJSON(w, http.StatusOK, weatherData)
}
