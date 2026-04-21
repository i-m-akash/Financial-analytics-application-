# Mutual Fund Analytics Service

A production-grade Go service for Mutual Fund NAV ingestion and analytics.

## Features
- Full historical data ingestion (up to 10 years).
- Multi-window rate limiting (Sec, Min, Hour) with SQLite persistence.
- Precomputed analytics (Rolling Returns, CAGR, Max Drawdown).
- Resumable and fault-tolerant ingestion pipeline.
- REST API using Gin.

## Setup & Running

### Prerequisites
- Go 1.25+
- SQLite3

### Installation
1. Clone the repository.
2. Install dependencies:
   ```bash
   go mod tidy
   ```
3. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

### API Endpoints
- `GET /funds`: List all funds. Filters: `?category=`, `?amc=`.
- `GET /funds/{code}`: Get fund metadata and latest NAV.
- `GET /funds/{code}/analytics?window=3Y`: Get precomputed analytics for a window (1Y, 3Y, 5Y, 10Y).
- `GET /funds/rank?category=Equity&window=3Y&sort_by=median_return`: Get ranked funds.
- `POST /sync/trigger`: Manually trigger the ingestion pipeline.
- `GET /sync/status`: Check current sync progress.

## Docker Support
```bash
docker build -t mf-analytics .
docker run -p 8080:8080 mf-analytics
```

## Testing
```bash
go test ./...
```
