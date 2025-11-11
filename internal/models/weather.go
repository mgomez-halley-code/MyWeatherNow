package models

import "time"

// WeatherRequest represents the incoming request for weather data
type WeatherRequest struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// WeatherResponse represents the response returned to the client
type WeatherResponse struct {
	Latitude           float64 `json:"latitude"`
	Longitude          float64 `json:"longitude"`
	Forecast           string  `json:"forecast"`
	Temperature        int     `json:"temperature"`
	TemperatureUnit    string  `json:"temperature_unit"`
	Characterization   string  `json:"characterization"`
	GeneratedAt        string  `json:"generated_at"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// NWS API Response structures

// PointsResponse represents the response from NWS /points endpoint
type PointsResponse struct {
	Properties PointsProperties `json:"properties"`
}

// PointsProperties contains the properties from points response
type PointsProperties struct {
	Forecast     string `json:"forecast"`
	ForecastZone string `json:"forecastZone"`
	County       string `json:"county"`
	TimeZone     string `json:"timeZone"`
}

// ForecastResponse represents the response from NWS /gridpoints forecast endpoint
type ForecastResponse struct {
	Properties ForecastProperties `json:"properties"`
}

// ForecastProperties contains forecast data
type ForecastProperties struct {
	Updated time.Time `json:"updated"`
	Periods []Period  `json:"periods"`
}

// Period represents a forecast period
type Period struct {
	Number           int    `json:"number"`
	Name             string `json:"name"`
	StartTime        string `json:"startTime"`
	EndTime          string `json:"endTime"`
	IsDaytime        bool   `json:"isDaytime"`
	Temperature      int    `json:"temperature"`
	TemperatureUnit  string `json:"temperatureUnit"`
	WindSpeed        string `json:"windSpeed"`
	WindDirection    string `json:"windDirection"`
	ShortForecast    string `json:"shortForecast"`
	DetailedForecast string `json:"detailedForecast"`
}

// TemperatureCharacterization represents temperature classification
type TemperatureCharacterization string

const (
	Hot      TemperatureCharacterization = "hot"
	Moderate TemperatureCharacterization = "moderate"
	Cold     TemperatureCharacterization = "cold"
)
