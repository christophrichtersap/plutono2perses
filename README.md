
# Plutono to Perses Dashboard Transformation

Transform Plutono dashboards to Perses format using Grafana as an intermediate step.

## Requirements

- Go 1.21+
- Docker
- curl

## Usage

```bash
# Build the importer
make build-importer

# Start Grafana
make start

# Transform dashboard
make transform INPUT_FILE=input.json OUTPUT_FILE=output.json

# Clean up
make clean
```

## Makefile Variables

All CLI flags are supported as Makefile variables:

| Variable        | Description          | Default     |
|-----------------|----------------------|-------------|
| `INPUT_FILE`    | Input dashboard file | required    |
| `OUTPUT_FILE`   | Output file          | required    |
| `DASHBOARD_NAME`| Override name        | -           |
| `GRAFANA_HOST`  | Grafana host         | localhost   |
| `IMPORTER_PORT` | Grafana port         | 13000       |
| `GRAFANA_USER`  | Username             | admin       |
| `GRAFANA_PASS`  | Password             | admin       |
| `GRAFANA_PORT`  | Docker port mapping  | 13000       |
| `CONTAINER_NAME`| Container name       | grafana-helper |

## Examples

```bash
# Basic transformation
make transform INPUT_FILE=dashboard.json OUTPUT_FILE=result.json

# Transform with custom name and credentials
make transform \
  INPUT_FILE=dashboard.json \
  OUTPUT_FILE=result.json \
  DASHBOARD_NAME="Production Metrics" \
  GRAFANA_USER=myuser \
  GRAFANA_PASS=mypass

# Transform with custom Grafana host
make transform \
  INPUT_FILE=source.json \
  OUTPUT_FILE=target.json \
  GRAFANA_HOST=grafana.company.com \
  IMPORTER_PORT=3000
```