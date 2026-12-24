# ESOF401 Feature Flag Service

Small Go service for feature flag rollout with Prometheus metrics, JSON logs and Grafana dashboard.

## Run

```bash
go mod tidy
docker compose up --build
```

App: http://localhost:8081

Prometheus: http://localhost:9090

Grafana: http://localhost:3000 (admin / admin)

Endpoints
GET /health

POST /flags

GET /flags

GET /flags/{name}/evaluate?user_id=...

GET /metrics
