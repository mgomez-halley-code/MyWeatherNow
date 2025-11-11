package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"weather-app-go/internal/models"
)

// mockWeatherService is a mock implementation of the weather service
type mockWeatherService struct {
	getWeatherFunc func(lat, lon float64) (*models.WeatherResponse, error)
}

func (m *mockWeatherService) GetWeather(lat, lon float64) (*models.WeatherResponse, error) {
	return m.getWeatherFunc(lat, lon)
}

func TestWeatherHandler_GetWeather(t *testing.T) {
	tests := []struct {
		name               string
		queryParams        string
		mockResponse       *models.WeatherResponse
		mockError          error
		expectedStatusCode int
		expectedBody       map[string]interface{}
		expectError        bool
	}{
		{
			name:        "Successful weather request",
			queryParams: "latitude=40.7128&longitude=-74.0060",
			mockResponse: &models.WeatherResponse{
				Latitude:         40.7128,
				Longitude:        -74.0060,
				Forecast:         "Partly Cloudy",
				Temperature:      72,
				TemperatureUnit:  "F",
				Characterization: "moderate",
				GeneratedAt:      "2025-11-11T15:30:00Z",
			},
			mockError:          nil,
			expectedStatusCode: http.StatusOK,
			expectedBody: map[string]interface{}{
				"latitude":         40.7128,
				"longitude":        -74.0060,
				"forecast":         "Partly Cloudy",
				"temperature":      float64(72),
				"characterization": "moderate",
			},
			expectError: false,
		},
		{
			name:               "Missing latitude parameter",
			queryParams:        "longitude=-74.0060",
			mockResponse:       nil,
			mockError:          nil,
			expectedStatusCode: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Bad Request",
			},
			expectError: true,
		},
		{
			name:               "Missing longitude parameter",
			queryParams:        "latitude=40.7128",
			mockResponse:       nil,
			mockError:          nil,
			expectedStatusCode: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Bad Request",
			},
			expectError: true,
		},
		{
			name:               "Invalid latitude format",
			queryParams:        "latitude=invalid&longitude=-74.0060",
			mockResponse:       nil,
			mockError:          nil,
			expectedStatusCode: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Bad Request",
			},
			expectError: true,
		},
		{
			name:               "Invalid longitude format",
			queryParams:        "latitude=40.7128&longitude=invalid",
			mockResponse:       nil,
			mockError:          nil,
			expectedStatusCode: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"error": "Bad Request",
			},
			expectError: true,
		},
		{
			name:               "Service returns error",
			queryParams:        "latitude=40.7128&longitude=-74.0060",
			mockResponse:       nil,
			mockError:          errors.New("NWS API unavailable"),
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody: map[string]interface{}{
				"error": "Internal Server Error",
			},
			expectError: true,
		},
		{
			name:        "Hot temperature characterization",
			queryParams: "latitude=34.0522&longitude=-118.2437",
			mockResponse: &models.WeatherResponse{
				Latitude:         34.0522,
				Longitude:        -118.2437,
				Forecast:         "Sunny",
				Temperature:      95,
				TemperatureUnit:  "F",
				Characterization: "hot",
				GeneratedAt:      "2025-11-11T15:30:00Z",
			},
			mockError:          nil,
			expectedStatusCode: http.StatusOK,
			expectedBody: map[string]interface{}{
				"characterization": "hot",
				"temperature":      float64(95),
			},
			expectError: false,
		},
		{
			name:        "Cold temperature characterization",
			queryParams: "latitude=44.9778&longitude=-93.2650",
			mockResponse: &models.WeatherResponse{
				Latitude:         44.9778,
				Longitude:        -93.2650,
				Forecast:         "Snowy",
				Temperature:      25,
				TemperatureUnit:  "F",
				Characterization: "cold",
				GeneratedAt:      "2025-11-11T15:30:00Z",
			},
			mockError:          nil,
			expectedStatusCode: http.StatusOK,
			expectedBody: map[string]interface{}{
				"characterization": "cold",
				"temperature":      float64(25),
			},
			expectError: false,
		},
		{
			name:        "Edge case - latitude at boundary",
			queryParams: "latitude=90&longitude=0",
			mockResponse: &models.WeatherResponse{
				Latitude:         90,
				Longitude:        0,
				Forecast:         "Clear",
				Temperature:      32,
				TemperatureUnit:  "F",
				Characterization: "cold",
				GeneratedAt:      "2025-11-11T15:30:00Z",
			},
			mockError:          nil,
			expectedStatusCode: http.StatusOK,
			expectedBody: map[string]interface{}{
				"latitude":  float64(90),
				"longitude": float64(0),
			},
			expectError: false,
		},
		{
			name:        "Edge case - longitude at boundary",
			queryParams: "latitude=0&longitude=180",
			mockResponse: &models.WeatherResponse{
				Latitude:         0,
				Longitude:        180,
				Forecast:         "Clear",
				Temperature:      80,
				TemperatureUnit:  "F",
				Characterization: "hot",
				GeneratedAt:      "2025-11-11T15:30:00Z",
			},
			mockError:          nil,
			expectedStatusCode: http.StatusOK,
			expectedBody: map[string]interface{}{
				"latitude":  float64(0),
				"longitude": float64(180),
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mock service
			mockService := &mockWeatherService{
				getWeatherFunc: func(lat, lon float64) (*models.WeatherResponse, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockResponse, nil
				},
			}

			// Create handler with mock service
			// We'll create a simple service wrapper
			weatherService := &weatherServiceWrapper{mock: mockService}
			handler := NewWeatherHandler(weatherService)

			// Create request
			req := httptest.NewRequest("GET", "/api/v1/weather?"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			// Execute
			handler.GetWeather(w, req)

			// Assert status code
			if w.Code != tt.expectedStatusCode {
				t.Errorf("Status code = %d, want %d", w.Code, tt.expectedStatusCode)
			}

			// Parse response body
			var responseBody map[string]interface{}
			if err := json.NewDecoder(w.Body).Decode(&responseBody); err != nil {
				t.Fatalf("Failed to decode response body: %v", err)
			}

			// Assert expected fields
			for key, expectedValue := range tt.expectedBody {
				actualValue, exists := responseBody[key]
				if !exists {
					t.Errorf("Expected field %s not found in response", key)
					continue
				}
				if actualValue != expectedValue {
					t.Errorf("Field %s = %v, want %v", key, actualValue, expectedValue)
				}
			}

			// Check Content-Type header
			contentType := w.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Content-Type = %s, want application/json", contentType)
			}
		})
	}
}

// weatherServiceWrapper wraps the mock to satisfy the interface
type weatherServiceWrapper struct {
	mock *mockWeatherService
}

func (w *weatherServiceWrapper) GetWeather(lat, lon float64) (*models.WeatherResponse, error) {
	return w.mock.GetWeather(lat, lon)
}

// Benchmark tests
func BenchmarkWeatherHandler_GetWeather(b *testing.B) {
	mockService := &mockWeatherService{
		getWeatherFunc: func(lat, lon float64) (*models.WeatherResponse, error) {
			return &models.WeatherResponse{
				Latitude:         lat,
				Longitude:        lon,
				Forecast:         "Partly Cloudy",
				Temperature:      72,
				TemperatureUnit:  "F",
				Characterization: "moderate",
				GeneratedAt:      "2025-11-11T15:30:00Z",
			}, nil
		},
	}

	weatherService := &weatherServiceWrapper{mock: mockService}
	handler := NewWeatherHandler(weatherService)

	req := httptest.NewRequest("GET", "/api/v1/weather?latitude=40.7128&longitude=-74.0060", nil)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		handler.GetWeather(w, req)
	}
}
