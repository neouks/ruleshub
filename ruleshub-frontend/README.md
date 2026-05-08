# RulesHub

A lightweight security rule management platform.

## Prerequisites

- Go 1.20+
- MongoDB

## Setup

1. **Install Dependencies**:
   ```bash
   go mod tidy
   ```
   *Note: Ensure you have proper network access to `proxy.golang.org` or `goproxy.cn`.*

2. **Configuration**:
   Edit `config/config.yaml` to match your environment.

3. **Run**:
   ```bash
   go run cmd/server/main.go
   ```

## Frontend API Configuration

The frontend uses same-origin API requests by default:

```text
/api/v1
```

This works for internet deployments where the Go server serves both the frontend and backend API on the same domain. For local Vite development, `/api` is proxied to `VITE_DEV_API_TARGET` and defaults to `http://localhost:8081`.

If the frontend and backend are deployed on different origins, set:

```bash
VITE_API_URL=https://your-api.example.com/api/v1
```

## Architecture

- **Engine**: Uses `neutron` for POC scanning.
- **Database**: MongoDB.
- **API**: Gin framework.

## API Endpoints

- `POST /api/v1/pocs`: Create a POC
- `POST /api/v1/pocs/test`: Test a POC

## API Usage Examples

### Search POCs

#### 1. Keyword Search
Search by POC name or ID.
```bash
curl "http://localhost:8080/api/v1/pocs?keyword=struts2"
```

#### 2. Content Search
Search within the raw YAML content of POCs.
```bash
curl "http://localhost:8080/api/v1/pocs?content=author:%20admin"
```

#### 3. Filter by Severity
Filter POCs by severity level (e.g., critical, high, medium, low, info).
```bash
curl "http://localhost:8080/api/v1/pocs?severity=critical"
```

#### 4. Filter by Tags
Filter POCs by specific tags.
```bash
curl "http://localhost:8080/api/v1/pocs?tags=cve,rce"
```

#### 5. Filter by Source
Filter POCs by their source origin.
```bash
curl "http://localhost:8080/api/v1/pocs?source=github-nuclei"
```

#### 6. Filter by Date Range
Filter POCs created within a specific date range (YYYY-MM-DD).
```bash
curl "http://localhost:8080/api/v1/pocs?start_date=2023-01-01&end_date=2023-12-31"
```

#### 7. Combined Search
Combine multiple filters for precise search.
```bash
# Search for high severity POCs containing "upload" keyword, tagged with "cve", created in 2024
curl "http://localhost:8080/api/v1/pocs?keyword=upload&severity=high&tags=cve&start_date=2024-01-01"
```

#### 8. Pagination and Sorting
Pagination and sorting parameters.
```bash
# Page 1, 20 items per page, sorted by created_at descending
curl "http://localhost:8080/api/v1/pocs?page=1&page_size=20&sort_field=created_at&sort_order=descend"
```
