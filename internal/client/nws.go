package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"weather-app-go/internal/models"
)

// NWSClient handles communication with the National Weather Service API
type NWSClient struct {
	baseURL    string
	httpClient *http.Client
	userAgent  string
}

// NewNWSClient creates a new NWS API client
func NewNWSClient(baseURL, userAgent string, timeout time.Duration) *NWSClient {
	return &NWSClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: timeout,
		},
		userAgent: userAgent,
	}
}

// GetPointData retrieves the grid point data for given coordinates
func (c *NWSClient) GetPointData(lat, lon float64) (*models.PointsResponse, error) {
	url := fmt.Sprintf("%s/points/%.4f,%.4f", c.baseURL, lat, lon)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("NWS API returned status %d: %s", resp.StatusCode, string(body))
	}

	var pointsResp models.PointsResponse
	if err := json.NewDecoder(resp.Body).Decode(&pointsResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &pointsResp, nil
}

// GetForecast retrieves the forecast from the given forecast URL
func (c *NWSClient) GetForecast(forecastURL string) (*models.ForecastResponse, error) {
	req, err := http.NewRequest("GET", forecastURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("NWS API returned status %d: %s", resp.StatusCode, string(body))
	}

	var forecastResp models.ForecastResponse
	if err := json.NewDecoder(resp.Body).Decode(&forecastResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &forecastResp, nil
}
