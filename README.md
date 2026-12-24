# ESOF401 Feature Flag Service

A small Go microservice for feature flag rollout with deterministic percentage evaluation, structured JSON logging, Prometheus metrics, Grafana dashboards and GitHub Actions CI/CD

Developed for **ESOF401 – Software Deployment and Maintenance** (İstanbul Nişantaşı University)

- **Author:** Nikita Kuznetsov
- **Student ID:** 20232022044
- **Repository:** https://github.com/NEKuS73/deployProject

## Architecture & Tools

- **Go (`net/http`, `log/slog`)** – HTTP API, structured JSON logs, Prometheus instrumentation
- **Docker + Docker Compose** – multi-stage build, runs app + Prometheus + Grafana together
- **Prometheus** – scrapes `/metrics` every 5 seconds
- **Grafana** – provisioned datasource and dashboard (4 panels)
- **GitHub Actions** – CI pipeline: `go vet` → `go test -race` → `go build` → `docker build`

## Project Structure

```text
deployProj/
├── .github/workflows/ci.yml     # GitHub Actions CI pipeline
├── cmd/server/main.go           # Entry point, routes, graceful shutdown
├── internal/
│   ├── flagstore/store.go       # In-memory flag store, FNV-1a deterministic rollout
│   ├── handlers/handlers.go     # HTTP handlers + handlers_test.go
│   ├── logging/logging.go       # JSON slog logger
│   └── metrics/metrics.go       # Prometheus registry, counters, histograms
├── prometheus/prometheus.yml    # Scrape config (featureflags:8080/metrics)
├── grafana/
│   ├── dashboards/featureflags.json
│   └── provisioning/            # Datasource + dashboard auto-provisioning
├── Dockerfile
├── docker-compose.yml
├── .env.example
├── .gitignore
├── go.mod
└── go.sum
```

Quick Start
Prerequisites: Docker Desktop (with Docker Compose)

```bash
git clone https://github.com/NEKuS73/deployProject.git
cd deployProject
docker compose up -d --build

```

Or, if running the Go binary directly:

```bash
go mod tidy
go run ./cmd/server

```

## Services

| Service          | URL                   | Notes                                                                                          |
| ---------------- | --------------------- | ---------------------------------------------------------------------------------------------- |
| Feature Flag API | http://localhost:8081 | Host `8081` → container `8080`                                                                 |
| Prometheus       | http://localhost:9090 | Target `featureflags:8080/metrics`                                                             |
| Grafana          | http://localhost:3000 | Dashboard provisioned automatically; local default login `admin / admin` (override via `.env`) |

Environment variables are documented in `.env.example`; `.env` is ignored via `.gitignore` and is not committed

## API Endpoints

| Method | Path                                 | Description                                                      |
| ------ | ------------------------------------ | ---------------------------------------------------------------- |
| `GET`  | `/health`                            | Liveness check → `{"status":"ok"}`                               |
| `POST` | `/flags`                             | Create/update flag: `{"name":"...","enabled":true,"rollout":50}` |
| `GET`  | `/flags`                             | List all flags                                                   |
| `GET`  | `/flags/{name}/evaluate?user_id=...` | Evaluate flag deterministically for a user (`on`/`off`)          |
| `GET`  | `/metrics`                           | Prometheus metrics                                               |

## Example Usage

PowerShell:

```powershell

# Health
curl.exe http://localhost:8081/health

# Create a flag with 50% rollout
Invoke-RestMethod -Method Post -Uri http://localhost:8081/flags `  -ContentType "application/json"`
-Body '{"name":"new_checkout","enabled":true,"rollout":50}'

# Evaluate for 100 users (generates traffic + metrics)
for ($i = 1; $i -le 100; $i++) {
  Invoke-RestMethod -Uri "http://localhost:8081/flags/new_checkout/evaluate?user_id=u$i" | Out-Null
}

# Trigger WARN log (invalid rollout)
Invoke-RestMethod -Method Post -Uri http://localhost:8081/flags `  -ContentType "application/json"`
-Body '{"name":"bad","enabled":true,"rollout":150}' -ErrorAction SilentlyContinue

# Trigger ERROR log (missing user_id)
Invoke-RestMethod -Uri "http://localhost:8081/flags/new_checkout/evaluate" -ErrorAction SilentlyContinue

```

Note: GET / returns 404 page not found by design because the root path is not an API endpoint

## Observability

- Logs: structured JSON on stdout (INFO, WARN, ERROR). View with:

```bash
docker compose logs featureflags --tail 30

```

- Metrics: flag_evaluations_total{flag,result}, flag_evaluation_duration_seconds{flag}, flag_validation_errors_total, flags_created_total

- Grafana dashboard: “Feature Flags — Nikita Kuznetsov (ESOF401)” with panels for evaluation rate, p95 latency, validation errors and flags created

## Tests

```bash
go test -v -race ./...

```

Covers deterministic on/off distribution (TestEvaluateFlagDistribution) and invalid rollout validation (TestInvalidRollout)

## CI/CD

Every push to main runs .github/workflows/ci.yml:

1. Checkout + setup Go

2. go mod download

3. go vet ./...

4. go test -v -race ./...

5. go build

6. docker build

## Stop

```bash
docker compose down

```
