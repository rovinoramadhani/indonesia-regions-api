# Indonesia Regions API

🌐 **Language:** [Bahasa Indonesia](README.md) · [中文](README.zh-CN.md) · English

A lightweight REST/JSON API for Indonesian administrative regions: provinces, regencies/cities, districts, and postal codes. It provides **get**, **list**, and **validate** endpoints. Use it from any language (Laravel, Node, Python, Go, or curl).

📘 **API documentation:** run the service and open `http://localhost:8080/docs`, or read [`docs/openapi.yaml`](docs/openapi.yaml) directly (OpenAPI 3.0, readable by humans and AI tools).

## Data source

The main data comes from **[rovinoramadhani/indonesia-regions-postal-code](https://github.com/rovinoramadhani/indonesia-regions-postal-code)** (`json/` folder): `province.json`, `regency.json`, `district.json`, `postal_code.json`.

That repository exports data originally compiled by **cahya dsn** ([github.com/cahyadsn](https://github.com/cahyadsn)), based on Kepmendagri No. 300.2.2-2138 of 2025. Many thanks to the original author.

> **License note:** the source repository has no automatically detected license. Check its terms of use before commercial use.

The data is copied to `internal/data/json/` and embedded into the binary with `go:embed`, so the service needs no database at runtime.

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/healthz` | Service health check |
| GET | `/v1/provinces` | All provinces |
| GET | `/v1/provinces/{code}` | Province detail |
| GET | `/v1/provinces/{code}/regencies` | Regencies/cities in a province |
| GET | `/v1/regencies?province_code=` | List regencies (optional filter) |
| GET | `/v1/regencies/{code}` | Regency detail |
| GET | `/v1/regencies/{code}/districts` | Districts in a regency |
| GET | `/v1/districts/{code}` | District detail |
| GET | `/v1/postal-codes/{postal_code}` | Locations for a postal code |
| POST | `/v1/validate/region` | Validate province → regency → district hierarchy |
| POST | `/v1/validate/postal-code` | Validate a postal code, optionally with region filters |
| GET | `/docs` | Interactive documentation |
| GET | `/openapi.yaml` | OpenAPI specification |

### Response format

- Success: `{"data": ...}`
- Error: `{"error": {"code": "not_found", "message": "..."}}` with status `404`, `400`, or `500`
- `validate/*` endpoints always return `200`. An invalid result is reported in `valid` and `errors`.

### Examples

```bash
# Postal code -> locations
curl http://localhost:8080/v1/postal-codes/10110

# Validate region hierarchy
curl -X POST http://localhost:8080/v1/validate/region \
  -H 'Content-Type: application/json' \
  -d '{"province_code":"11","regency_code":"11.01","district_code":"11.01.01"}'

# Validate postal code with a province filter
curl -X POST http://localhost:8080/v1/validate/postal-code \
  -H 'Content-Type: application/json' \
  -d '{"postal_code":"10110","province_code":"31"}'
```

## Project layout

```
main.go                  # entry point: config, data, HTTP server, graceful shutdown
docs/
  openapi.yaml           # OpenAPI specification (documentation source)
  index.html             # Redoc page served at /docs
  docs.go                # embeds the docs into the binary
internal/
  config/                # environment configuration
  data/                  # embedded JSON data + in-memory index
  service/               # search and validation logic
  httpapi/               # router, handlers, and HTTP tests
Dockerfile
docker-compose.yml
Makefile
```

## How to run

### Prerequisites

- Go 1.27+
- Docker & Docker Compose (for container deployment)

### 1. Run directly with Go

```bash
make run              # default port 8080
PORT=9000 make run    # change the port
```

### 2. Build a binary

```bash
make build            # output in bin/indonesia-regions-api
./bin/indonesia-regions-api
```

### 3. Deploy as a service (Docker)

```bash
make deploy           # build the image and run in background
make status           # check status
make logs             # view logs
make undeploy         # stop
```

The container restarts automatically after a crash and after a reboot (as long as Docker runs). Resource limits in `docker-compose.yml`: **500 MB RAM** and **1 CPU**.

Change the host port with `HOST_PORT`:

```bash
HOST_PORT=6000 make deploy
```

### 4. Test

```bash
make test
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP port inside the container/host |
| `HOST_PORT` | `8080` | Port exposed on the host (compose) |
| `GOMEMLIMIT` | `400MiB` | Go memory limit set in compose |

## License

Project code: choose your own license. Region data follows the terms of the source repository and the original data.
