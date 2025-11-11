# Weather Service API

A professional Go HTTP server that provides weather forecasts using the National Weather Service API.

## Features

- RESTful API endpoint for weather forecasts
- Accepts latitude and longitude coordinates
- Returns current forecast with temperature characterization (hot/cold/moderate)
- Clean architecture with separation of concerns
- Structured logging with Logrus (JSON/Text format support)
- Middleware for logging, CORS, and error recovery
- Configurable via environment variables
- Production-ready error handling

## Project Structure

```
weather-app-go/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── api/
│   │   ├── handlers/               # HTTP request handlers
│   │   │   └── weather.go
│   │   ├── middleware/             # HTTP middleware
│   │   │   └── middleware.go
│   │   └── router.go               # Route definitions
│   ├── service/
│   │   └── weather.go              # Business logic
│   ├── client/
│   │   └── nws.go                  # NWS API client
│   └── models/
│       └── weather.go              # Data structures
├── config/
│   └── config.go                   # Configuration management
├── go.mod
├── go.sum
├── .env.example
├── .gitignore
└── README.md
```

## Prerequisites

- Go 1.21 or higher
- Internet connection (to access National Weather Service API)

## Installation

1. Clone or download this repository:
```bash
cd weather-app-go
```

2. Install dependencies:
```bash
go mod download
```

3. (Optional) Copy `.env.example` to `.env` and customize configuration:
```bash
copy .env.example .env
```

## Configuration

The application can be configured via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `LOG_LEVEL` | Logging level (trace, debug, info, warn, error, fatal, panic) | `info` |
| `LOG_FORMAT` | Log output format (json, text) | `json` |
| `NWS_API_BASE_URL` | NWS API base URL | `https://api.weather.gov` |
| `REQUEST_TIMEOUT` | HTTP request timeout (seconds) | `10` |
| `TEMP_HOT_THRESHOLD` | Temperature threshold for "hot" (°F) | `75` |
| `TEMP_COLD_THRESHOLD` | Temperature threshold for "cold" (°F) | `50` |

## Running the Application

### Development Mode

```bash
go run cmd/server/main.go
```

## API Endpoints

### Get Weather Forecast

**Endpoint:** `GET /api/v1/weather`

**Query Parameters:**
- `latitude` (required): Latitude coordinate (-90 to 90)
- `longitude` (required): Longitude coordinate (-180 to 180)

**Example Request:**
```bash
curl "http://localhost:8080/api/v1/weather?latitude=39.7456&longitude=-97.0892"
```

**Example Response:**
```json
{
  "latitude": 39.7456,
  "longitude": -97.0892,
  "forecast": "Partly Cloudy",
  "temperature": 72,
  "temperature_unit": "F",
  "characterization": "moderate",
  "generated_at": "2025-11-11T15:30:00Z"
}
```

**Temperature Characterization:**
- `hot`: Temperature >= 75°F (configurable)
- `cold`: Temperature <= 50°F (configurable)
- `moderate`: Temperature between cold and hot thresholds

**Error Response:**
```json
{
  "error": "Bad Request",
  "message": "latitude and longitude query parameters are required"
}
```

## Example Usage

### Using curl

```bash
# Weather in New York City
curl "http://localhost:8080/api/v1/weather?latitude=40.7128&longitude=-74.0060"

# Weather in Los Angeles
curl "http://localhost:8080/api/v1/weather?latitude=34.0522&longitude=-118.2437"

# Weather in Kansas (Geographic center of contiguous US)
curl "http://localhost:8080/api/v1/weather?latitude=39.8283&longitude=-98.5795"
```

### Using PowerShell (Windows)

```powershell
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/weather?latitude=40.7128&longitude=-74.0060"
```

### Using a web browser

Simply navigate to:
```
http://localhost:8080/api/v1/weather?latitude=40.7128&longitude=-74.0060
```

## Testing

### Unit Tests

The project includes comprehensive table-driven tests with **93.1%** coverage for handlers and **42.9%** for business logic.

Run all tests:
```bash
go test ./... -v
```

Run tests with coverage:
```bash
go test ./... -cover
```

Generate coverage report:
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

See [TESTING.md](TESTING.md) for detailed testing documentation.

## Architecture Decisions

### Separation of Concerns
- **Handlers**: Handle HTTP request/response logic
- **Service**: Contains business logic (temperature characterization, forecast selection)
- **Client**: Manages external API communication
- **Models**: Define data structures
- **Config**: Centralizes configuration management

### Error Handling
- Proper error propagation through layers
- Meaningful error messages to clients
- Logging for debugging

### Middleware
- **Logging**: Tracks all incoming requests with structured logging
- **Recovery**: Prevents panics from crashing the server
- **CORS**: Enables cross-origin requests

### Structured Logging with Logrus
- **JSON Format**: Machine-readable structured logs (default)
- **Text Format**: Human-readable colored logs for development
- **Configurable Log Levels**: trace, debug, info, warn, error, fatal, panic
- **Request Logging**: Automatic logging of method, URI, status, duration, user agent
- **Error Context**: Rich error logging with contextual fields

Example JSON log output:
```json
{
  "duration_ms": 234,
  "level": "info",
  "method": "GET",
  "msg": "HTTP request",
  "remote_addr": "127.0.0.1:52341",
  "status": 200,
  "time": "2025-11-11T15:30:45Z",
  "uri": "/api/v1/weather?latitude=40.7128&longitude=-74.0060",
  "user_agent": "curl/8.0.1"
}
```

### Configurability
- Environment-based configuration
- Sensible defaults for quick setup
- Easy to adjust temperature thresholds and logging preferences

## National Weather Service API

This application uses the [National Weather Service API](https://www.weather.gov/documentation/services-web-api):

1. First calls `/points/{lat},{lon}` to get the forecast URL for coordinates
2. Then calls the returned forecast URL to get weather data
3. Extracts today's forecast and temperature information

**Note:** The NWS API only provides weather data for locations within the United States.

## Limitations

- Only supports locations within the United States (NWS API limitation)
- Returns forecast for "today" - the current or next forecast period
- Temperature characterization uses Fahrenheit

## Future Enhancements

- Add caching to reduce API calls
- Support for multiple days forecast
- Unit tests for all components
- Docker containerization
- Metrics and monitoring
- Rate limiting
- Authentication

## Support

For issues with the National Weather Service API, visit: https://www.weather.gov/documentation/services-web-api
