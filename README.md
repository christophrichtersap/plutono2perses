
# Dashboard UI Export Tool

A Go-based tool that extracts dashboard JSON exactly like the JavaScript `dashboard-ui-export.js` script, using headless browser automation to match the UI export behavior.

## Features

- **Single Binary**: Replaces the original JavaScript + shell script setup with one Go binary
- **Exact UI Export**: Uses browser automation to extract dashboards exactly as they appear in Grafana's "Export as code" feature
- **Full Cycle**: Imports dashboard → Grafana processes it → Extract via UI → Get final JSON
- **Identical Output**: Produces the same JSON formatting as JavaScript `JSON.stringify(dashboard, null, 2)`

## Requirements

- Go 1.21+
- Docker
- Chrome/Chromium (for headless browser automation)

## Quick Start

```bash
# 1. Start Grafana container
make start

# 2. Transform dashboard (import → UI extract)
make transform INPUT_FILE=input.json OUTPUT_FILE=output.json

# 3. Stop Grafana when done
make stop
```

## Available Commands

| Command | Description |
|---------|-------------|
| `make start` | Start Grafana container with anonymous access |
| `make stop` | Stop and remove Grafana container |
| `make transform` | Import dashboard and extract via UI (main functionality) |

## Configuration Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `INPUT_FILE` | Input dashboard JSON file | **required** |
| `OUTPUT_FILE` | Output file path | **required** |
| `GRAFANA_HOST` | Grafana hostname | `localhost` |
| `IMPORTER_PORT` | Grafana port | `13000` |
| `GRAFANA_USER` | Grafana username | `admin` |
| `GRAFANA_PASS` | Grafana password | `admin` |

## Examples

```bash
# Basic usage
make start
make transform INPUT_FILE=dashboard.json OUTPUT_FILE=result.json
make stop

# Custom Grafana instance
make transform \
  INPUT_FILE=source.json \
  OUTPUT_FILE=target.json \
  GRAFANA_HOST=my-grafana.local \
  IMPORTER_PORT=3000

# Different credentials
make transform \
  INPUT_FILE=input.json \
  OUTPUT_FILE=output.json \
  GRAFANA_USER=myuser \
  GRAFANA_PASS=mypass
```

## How It Works

1. **Import**: Uploads the dashboard JSON to Grafana via API
2. **Process**: Grafana processes and renders the dashboard 
3. **Extract**: Uses headless Chrome to navigate to dashboard and click "Export as code"
4. **Capture**: Extracts the final JSON from Monaco editor (exactly like the UI)

This ensures the output matches exactly what you'd get from manually exporting via Grafana's UI.