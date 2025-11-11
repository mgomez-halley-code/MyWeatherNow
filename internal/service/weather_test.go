package service

import (
	"testing"
	"time"
	"weather-app-go/config"
	"weather-app-go/internal/models"
)

func TestCharacterizeTemperature(t *testing.T) {
	tests := []struct {
		name           string
		temperature    int
		hotThreshold   int
		coldThreshold  int
		expectedResult models.TemperatureCharacterization
	}{
		{
			name:           "Hot temperature - at threshold",
			temperature:    75,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Hot,
		},
		{
			name:           "Hot temperature - above threshold",
			temperature:    85,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Hot,
		},
		{
			name:           "Cold temperature - at threshold",
			temperature:    50,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Cold,
		},
		{
			name:           "Cold temperature - below threshold",
			temperature:    32,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Cold,
		},
		{
			name:           "Moderate temperature - middle range",
			temperature:    65,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Moderate,
		},
		{
			name:           "Moderate temperature - just above cold",
			temperature:    51,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Moderate,
		},
		{
			name:           "Moderate temperature - just below hot",
			temperature:    74,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Moderate,
		},
		{
			name:           "Extreme heat",
			temperature:    110,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Hot,
		},
		{
			name:           "Extreme cold",
			temperature:    -10,
			hotThreshold:   75,
			coldThreshold:  50,
			expectedResult: models.Cold,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			tempConfig := config.TempConfig{
				HotThreshold:  tt.hotThreshold,
				ColdThreshold: tt.coldThreshold,
			}
			service := NewWeatherService(nil, tempConfig)

			// Execute
			result := service.characterizeTemperature(tt.temperature)

			// Assert
			if result != tt.expectedResult {
				t.Errorf("characterizeTemperature(%d) = %v, want %v",
					tt.temperature, result, tt.expectedResult)
			}
		})
	}
}

func TestFindTodayForecast(t *testing.T) {
	now := time.Now().UTC()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")

	tests := []struct {
		name           string
		periods        []models.Period
		expectedIndex  int // -1 means nil expected
		expectedReason string
	}{
		{
			name: "Period with 'Today' in name",
			periods: []models.Period{
				{Name: "Tonight", StartTime: yesterday + "T20:00:00Z"},
				{Name: "Today", StartTime: yesterday + "T12:00:00Z"},
				{Name: "Tomorrow", StartTime: tomorrow + "T08:00:00Z"},
			},
			expectedIndex:  1,
			expectedReason: "should match 'Today' in name",
		},
		{
			name: "Period with 'This Afternoon' in name",
			periods: []models.Period{
				{Name: "Yesterday", StartTime: yesterday + "T08:00:00Z"},
				{Name: "This Afternoon", StartTime: yesterday + "T14:00:00Z"},
				{Name: "Tonight", StartTime: yesterday + "T20:00:00Z"},
			},
			expectedIndex:  1,
			expectedReason: "should match 'This Afternoon' in name",
		},
		{
			name: "Period with 'This Morning' in name",
			periods: []models.Period{
				{Name: "This Morning", StartTime: yesterday + "T08:00:00Z"},
				{Name: "Tonight", StartTime: yesterday + "T20:00:00Z"},
			},
			expectedIndex:  0,
			expectedReason: "should match 'This Morning' in name",
		},
		{
			name: "Period matching today's date",
			periods: []models.Period{
				{Name: "Monday", StartTime: yesterday + "T12:00:00Z"},
				{Name: "Tuesday", StartTime: today + "T12:00:00Z"},
				{Name: "Wednesday", StartTime: tomorrow + "T12:00:00Z"},
			},
			expectedIndex:  1,
			expectedReason: "should match by date comparison",
		},
		{
			name: "Name match takes precedence over date",
			periods: []models.Period{
				{Name: "Monday", StartTime: yesterday + "T08:00:00Z"},
				{Name: "Today", StartTime: yesterday + "T12:00:00Z"},
			},
			expectedIndex:  1,
			expectedReason: "name match should take precedence",
		},
		{
			name: "Fallback to first period",
			periods: []models.Period{
				{Name: "Monday", StartTime: yesterday + "T12:00:00Z"},
				{Name: "Tuesday", StartTime: tomorrow + "T12:00:00Z"},
			},
			expectedIndex:  0,
			expectedReason: "should fallback to first period when no match",
		},
		{
			name:           "Empty periods slice",
			periods:        []models.Period{},
			expectedIndex:  -1,
			expectedReason: "should return nil for empty slice",
		},
		{
			name:           "Nil periods slice",
			periods:        nil,
			expectedIndex:  -1,
			expectedReason: "should return nil for nil slice",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			service := NewWeatherService(nil, config.TempConfig{})

			// Execute
			result := service.findTodayForecast(tt.periods)

			// Assert
			if tt.expectedIndex == -1 {
				if result != nil {
					t.Errorf("findTodayForecast() = %v, want nil (%s)",
						result, tt.expectedReason)
				}
			} else {
				if result == nil {
					t.Errorf("findTodayForecast() = nil, want period at index %d (%s)",
						tt.expectedIndex, tt.expectedReason)
					return
				}
				expected := &tt.periods[tt.expectedIndex]
				if result.Name != expected.Name || result.StartTime != expected.StartTime {
					t.Errorf("findTodayForecast() = {Name: %s, StartTime: %s}, want {Name: %s, StartTime: %s} (%s)",
						result.Name, result.StartTime,
						expected.Name, expected.StartTime,
						tt.expectedReason)
				}
			}
		})
	}
}

func TestFindTodayForecast_PointerStability(t *testing.T) {
	// This test ensures we're returning a pointer to the slice element,
	// not a pointer to a loop variable (which would be a bug)
	periods := []models.Period{
		{Name: "Today", Temperature: 72, StartTime: time.Now().UTC().Format(time.RFC3339)},
	}

	service := NewWeatherService(nil, config.TempConfig{})
	result := service.findTodayForecast(periods)

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	// Verify we got the correct pointer
	if &periods[0] != result {
		t.Error("Result pointer does not match expected slice element address")
	}

	// Verify the data is correct
	if result.Name != "Today" {
		t.Errorf("Result name = %s, want 'Today'", result.Name)
	}
	if result.Temperature != 72 {
		t.Errorf("Result temperature = %d, want 72", result.Temperature)
	}
}

// Benchmark tests
func BenchmarkCharacterizeTemperature(b *testing.B) {
	tempConfig := config.TempConfig{
		HotThreshold:  75,
		ColdThreshold: 50,
	}
	service := NewWeatherService(nil, tempConfig)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.characterizeTemperature(65)
	}
}

func BenchmarkFindTodayForecast(b *testing.B) {
	now := time.Now().UTC()
	today := now.Format("2006-01-02")

	periods := []models.Period{
		{Name: "This Morning", StartTime: today + "T08:00:00Z"},
		{Name: "This Afternoon", StartTime: today + "T14:00:00Z"},
		{Name: "Tonight", StartTime: today + "T20:00:00Z"},
	}

	service := NewWeatherService(nil, config.TempConfig{})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.findTodayForecast(periods)
	}
}
