package service

import (
	"fmt"
	"strings"
	"time"
	"weather-app-go/config"
	"weather-app-go/internal/client"
	"weather-app-go/internal/models"

	"github.com/sirupsen/logrus"
)

var log = logrus.New()

// SetLogger allows setting a custom logrus instance
func SetLogger(logger *logrus.Logger) {
	log = logger
}

// Period name constants
const (
	PeriodNameToday         = "Today"
	PeriodNameThisAfternoon = "This Afternoon"
	PeriodNameThisMorning   = "This Morning"
)

// WeatherService handles weather-related business logic
type WeatherService struct {
	nwsClient  *client.NWSClient
	tempConfig config.TempConfig
}

// NewWeatherService creates a new weather service
func NewWeatherService(nwsClient *client.NWSClient, tempConfig config.TempConfig) *WeatherService {
	return &WeatherService{
		nwsClient:  nwsClient,
		tempConfig: tempConfig,
	}
}

// GetWeather retrieves weather data for the given coordinates
func (s *WeatherService) GetWeather(lat, lon float64) (*models.WeatherResponse, error) {
	// Validate coordinates
	if lat < -90 || lat > 90 {
		log.WithField("latitude", lat).Error("Invalid latitude value")
		return nil, fmt.Errorf("latitude must be between -90 and 90")
	}
	if lon < -180 || lon > 180 {
		log.WithField("longitude", lon).Error("Invalid longitude value")
		return nil, fmt.Errorf("longitude must be between -180 and 180")
	}

	// Get point data to retrieve forecast URL
	pointData, err := s.nwsClient.GetPointData(lat, lon)
	if err != nil {
		log.WithError(err).Error("Failed to get point data from NWS")
		return nil, fmt.Errorf("failed to get point data: %w", err)
	}

	// Get forecast data
	forecastData, err := s.nwsClient.GetForecast(pointData.Properties.Forecast)
	if err != nil {
		log.WithError(err).Error("Failed to get forecast from NWS")
		return nil, fmt.Errorf("failed to get forecast: %w", err)
	}

	// Find today's forecast
	todayPeriod := s.findTodayForecast(forecastData.Properties.Periods)
	if todayPeriod == nil {
		return nil, fmt.Errorf("no forecast available for today")
	}

	// Characterize temperature
	characterization := s.characterizeTemperature(todayPeriod.Temperature)

	// Build response
	response := &models.WeatherResponse{
		Latitude:         lat,
		Longitude:        lon,
		Forecast:         todayPeriod.ShortForecast,
		Temperature:      todayPeriod.Temperature,
		TemperatureUnit:  todayPeriod.TemperatureUnit,
		Characterization: string(characterization),
		GeneratedAt:      time.Now().UTC().Format(time.RFC3339),
	}

	return response, nil
}

// findTodayForecast finds the forecast period for today
func (s *WeatherService) findTodayForecast(periods []models.Period) *models.Period {
	now := time.Now().UTC()

	// Look for a period that represents "Today" or is the current/next period
	for i := range periods {
		// Check if the period name contains "Today" or "This Afternoon"
		if strings.Contains(periods[i].Name, PeriodNameToday) ||
			strings.Contains(periods[i].Name, PeriodNameThisAfternoon) ||
			strings.Contains(periods[i].Name, PeriodNameThisMorning) {
			return &periods[i]
		}

		// Parse start time and check if it's today
		startTime, err := time.Parse(time.RFC3339, periods[i].StartTime)
		if err == nil {
			if startTime.Year() == now.Year() &&
				startTime.YearDay() == now.YearDay() {
				return &periods[i]
			}
		}
	}

	// If no "Today" period found, return the first period as fallback
	if len(periods) > 0 {
		return &periods[0]
	}

	log.Warn("No periods available in forecast data")
	return nil
}

// characterizeTemperature classifies temperature as hot, cold, or moderate
func (s *WeatherService) characterizeTemperature(temp int) models.TemperatureCharacterization {
	if temp >= s.tempConfig.HotThreshold {
		return models.Hot
	}
	if temp <= s.tempConfig.ColdThreshold {
		return models.Cold
	}
	return models.Moderate
}
