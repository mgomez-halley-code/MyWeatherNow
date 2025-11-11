package api

import (
	"github.com/gorilla/mux"
	"weather-app-go/internal/api/handlers"
	"weather-app-go/internal/api/middleware"
)

// SetupRouter configures and returns the HTTP router
func SetupRouter(weatherHandler *handlers.WeatherHandler) *mux.Router {
	router := mux.NewRouter()

	// Apply global middleware
	router.Use(middleware.LoggingMiddleware)
	router.Use(middleware.RecoveryMiddleware)
	router.Use(middleware.CORSMiddleware)

	// API routes
	api := router.PathPrefix("/api/v1").Subrouter()

	// Weather endpoints
	api.HandleFunc("/weather", weatherHandler.GetWeather).Methods("GET")

	return router
}
