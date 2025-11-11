package main

import (
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"weather-app-go/config"
	"weather-app-go/internal/api"
	"weather-app-go/internal/api/handlers"
	"weather-app-go/internal/api/middleware"
	"weather-app-go/internal/client"
	"weather-app-go/internal/service"

	"github.com/sirupsen/logrus"
)

func main() {
	// Load configuration first
	cfg := config.Load()

	// Initialize and configure logrus
	log := logrus.New()

	// Set log format
	if cfg.Logging.Format == "json" {
		log.SetFormatter(&logrus.JSONFormatter{})
	} else {
		log.SetFormatter(&logrus.TextFormatter{
			FullTimestamp: true,
		})
	}

	log.SetOutput(os.Stdout)

	// Set log level
	level, err := logrus.ParseLevel(cfg.Logging.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	log.SetLevel(level)

	// Set logger for handlers, middleware, and service
	handlers.SetLogger(log)
	middleware.SetLogger(log)
	service.SetLogger(log)

	log.WithFields(logrus.Fields{
		"port":       cfg.Server.Port,
		"log_level":  cfg.Logging.Level,
		"log_format": cfg.Logging.Format,
	}).Info("Starting weather service")

	// Initialize NWS client
	nwsClient := client.NewNWSClient(
		cfg.NWS.BaseURL,
		cfg.NWS.UserAgent,
		cfg.NWS.RequestTimeout,
	)

	// Initialize weather service
	weatherService := service.NewWeatherService(nwsClient, cfg.Temperature)

	// Initialize handlers
	weatherHandler := handlers.NewWeatherHandler(weatherService)

	// Setup router
	router := api.SetupRouter(weatherHandler)

	// Create server
	server := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.WithFields(logrus.Fields{
			"port":             cfg.Server.Port,
			"weather_endpoint": "http://localhost:" + cfg.Server.Port + "/api/v1/weather?latitude=<lat>&longitude=<lon>",
		}).Info("Server started successfully")

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.WithError(err).Fatal("Server failed to start")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")
	log.Info("Server stopped")
}
