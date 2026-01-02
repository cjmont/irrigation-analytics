# Irrigation Analytics Service

REST API service for irrigation analytics and monitoring in agricultural platforms.

## Overview

This service provides:
- **Irrigation analytics endpoint** with year-over-year comparisons
- **Time-series data** with daily, weekly, and monthly aggregations
- **Sector breakdown** for detailed analysis
- **Database optimization** for large datasets
- **Observability** with structured logging and metrics
- **TLS termination** via Nginx reverse proxy

## Architecture

```
┌─────────────┐     HTTPS     ┌─────────────┐     HTTP     ┌─────────────┐
│   Client    │ ───────────── │    Nginx    │ ───────────── │   Go App    │
│             │    :8443      │   (TLS)     │    :8080      │             │
└─────────────┘               └─────────────┘               └──────┬──────┘
                                                                   │
                                                            ┌──────▼──────┐
                                                            │ PostgreSQL  │
                                                            │    :5432    │
                                                            └─────────────┘
```

### Layers
- **Controller**: HTTP handlers, request validation, response formatting
- **Service**: Business logic, metrics calculation, YoY comparisons
- **Repository**: Database access, optimized queries, aggregations

## Quick Start

### Prerequisites
- Docker & Docker Compose
- OpenSSL (for generating certificates)

### 1. Generate TLS Certificates
```bash
# Make script executable
chmod +x nginx/generate-certs.sh

# Generate self-signed certificates
./nginx/generate-certs.sh
```

### 2. Start Services
```bash
# Start PostgreSQL, App, and Nginx
docker-compose up -d

# Check logs
docker-compose logs -f app
```

### 3. Seed Database
```bash
# Run seeding (creates sample data)
docker-compose --profile seed up seed
```

### 4. Test the API
```bash
# Health check
curl -k https://localhost:8443/health

# Get analytics
curl -k "https://localhost:8443/v1/farms/1/irrigation/analytics?aggregation=daily"
```

## API Documentation

### Endpoint: GET /v1/farms/{farm_id}/irrigation/analytics

Returns irrigation analytics with year-over-year comparisons.

#### Query Parameters

| Parameter   | Type   | Required | Default | Description                           |
|-------------|--------|----------|---------|---------------------------------------|
| start_date  | string | No       | -30d    | ISO 8601 date (e.g., 2024-01-01T00:00:00Z) |
| end_date    | string | No       | now     | ISO 8601 date                         |
| sector_id   | int    | No       | all     | Filter by specific sector             |
| aggregation | string | No       | daily   | daily, weekly, or monthly             |

#### Example Request
```bash
curl -k "https://localhost:8443/v1/farms/1/irrigation/analytics?\
start_date=2024-01-01T00:00:00Z&\
end_date=2024-01-31T23:59:59Z&\
aggregation=daily"
```

#### Example Response
```json
{
  "farm_id": 1,
  "period": {
    "start": "2024-01-01T00:00:00Z",
    "end": "2024-01-31T23:59:59Z"
  },
  "aggregation": "daily",
  "metrics": {
    "total_irrigation_volume_mm": 450.5,
    "total_irrigation_events": 120,
    "average_efficiency": 0.85,
    "efficiency_range": {
      "min": 0.72,
      "max": 0.98
    },
    "same_period_-1": {
      "total_irrigation_volume_mm": 420.3,
      "total_irrigation_events": 115,
      "average_efficiency": 0.82
    },
    "period_comparison": {
      "vs_same_period_-1": {
        "volume_change_percent": 7.2,
        "events_change_percent": 4.3,
        "efficiency_change_percent": 3.7
      }
    }
  },
  "time_series": [
    {
      "date": "2024-01-01",
      "nominal_amount_mm": 12.5,
      "real_amount_mm": 10.8,
      "efficiency": 0.864,
      "event_count": 3
    }
  ],
  "sector_breakdown": [
    {
      "sector_id": 1,
      "sector_name": "Sector A - North",
      "total_volume_mm": 150.2,
      "average_efficiency": 0.88
    }
  ]
}
```

### Other Endpoints

| Endpoint   | Method | Description          |
|------------|--------|----------------------|
| /health    | GET    | Service health check |
| /metrics   | GET    | Service metrics      |

##  Database

### Schema

**farms**
| Column     | Type      | Description        |
|------------|-----------|-------------------|
| id         | uint      | Primary key       |
| name       | string    | Farm name         |
| created_at | timestamp | Creation time     |
| updated_at | timestamp | Last update       |

**irrigation_sectors**
| Column     | Type      | Description        |
|------------|-----------|-------------------|
| id         | uint      | Primary key       |
| farm_id    | uint      | FK to farms       |
| name       | string    | Sector name       |

**irrigation_data**
| Column               | Type          | Description        |
|---------------------|---------------|-------------------|
| id                  | uint          | Primary key       |
| farm_id             | uint          | FK to farms       |
| irrigation_sector_id| uint          | FK to sectors     |
| start_time          | timestamp     | Event start       |
| end_time            | timestamp     | Event end         |
| nominal_amount      | numeric(10,2) | Planned water (mm)|
| real_amount         | numeric(10,2) | Actual water (mm) |

### Indexes

The following indexes are created for query optimization:

```sql
-- Composite index for farm + time range queries
CREATE INDEX idx_irrigation_data_farm_time 
ON irrigation_data (farm_id, start_time);

-- Index for sector filtering
CREATE INDEX idx_irrigation_data_sector_time 
ON irrigation_data (irrigation_sector_id, start_time);

-- Composite index for farm + sector + time
CREATE INDEX idx_irrigation_data_farm_sector_time 
ON irrigation_data (farm_id, irrigation_sector_id, start_time);
```

### Query Performance

Use EXPLAIN ANALYZE to verify query performance:

```sql
EXPLAIN ANALYZE
SELECT 
  SUM(real_amount) as total_volume,
  COUNT(*) as total_events
FROM irrigation_data
WHERE farm_id = 1 
  AND start_time BETWEEN '2024-01-01' AND '2024-01-31';
```

## 🔧 Configuration

Environment variables:

| Variable      | Default                                        | Description            |
|---------------|------------------------------------------------|------------------------|
| SERVER_PORT   | 8080                                           | Application port       |
| DATABASE_URL  | postgres://postgres:postgres@db:5432/irrigation| PostgreSQL connection  |
| LOG_LEVEL     | info                                           | debug, info, warn, error|
| ENVIRONMENT   | development                                    | development, production|

## Testing

```bash
# Run unit tests
go test ./internal/service/... -v

# Run integration tests
go test ./internal/controller/... -v

# Run all tests with coverage
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

## Observability

### Structured Logging

All requests are logged with:
- HTTP method and path
- Status code
- Duration
- Client IP

### Metrics

Available at `/metrics`:
- Total requests
- Error count and rate
- Average latency
- Per-endpoint statistics

## TLS/HTTPS Setup

### Development (Self-signed)
```bash
./nginx/generate-certs.sh
```

### Production
1. Obtain certificates from CA (Let's Encrypt, etc.)
2. Place `server.crt` and `server.key` in `nginx/certs/`
3. Update `nginx.conf` if using different filenames

## Project Structure

```
irrigation-analytics/
├── cmd/
│   └── server/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── controller/
│   │   ├── irrigation_controller.go
│   │   └── irrigation_controller_test.go
│   ├── middleware/
│   │   └── middleware.go     # Logging, metrics, CORS
│   ├── model/
│   │   ├── models.go         # Database models
│   │   └── dto.go            # Request/Response DTOs
│   ├── repository/
│   │   └── irrigation_repository.go
│   └── service/
│       ├── irrigation_service.go
│       └── irrigation_service_test.go
├── scripts/
│   └── seed.go               # Database seeding
├── nginx/
│   ├── nginx.conf            # Nginx configuration
│   ├── certs/                # TLS certificates
│   └── generate-certs.sh     # Certificate generation
├── docker-compose.yml
├── Dockerfile
├── go.mod
└── README.md
```

## Design Decisions

### Database-Level Aggregations
All aggregations (SUM, AVG, COUNT) are performed in PostgreSQL rather than application code. This is more efficient for large datasets and reduces data transfer.

### Year-over-Year Comparisons
YoY metrics are calculated by querying the same date range shifted by 1 and 2 years. Edge cases (leap years, missing data) are handled gracefully.

### Efficiency Calculation
```
efficiency = real_amount / nominal_amount
```
Division by zero is handled by returning 0 when nominal_amount is 0.

