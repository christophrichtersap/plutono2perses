
CONTAINER_NAME ?= grafana-helper
GRAFANA_PORT ?= 13000
IMAGE_NAME ?= grafana/grafana:12.2.1

# Dashboard importer configuration variables
INPUT_FILE ?= 
OUTPUT_FILE ?= 
GRAFANA_HOST ?= localhost
IMPORTER_PORT ?= 13000
GRAFANA_USER ?= admin
GRAFANA_PASS ?= admin

.env:
	@if [ -z "$(INPUT_FILE)" ]; then \
		echo "ERROR: INPUT_FILE is not set"; \
		exit 1; \
	fi; \
	if [ -z "$(OUTPUT_FILE)" ]; then \
		echo "ERROR: OUTPUT_FILE is not set"; \
		exit 1; \
	fi;

# Build the Go binary
build-importer:
	go build -o bin/dashboard-importer ./cmd/dashboard-importer

# Start Grafana container
start:
	docker run -d -p $(GRAFANA_PORT):3000 --name=$(CONTAINER_NAME) \
	-e GF_AUTH_ANONYMOUS_ENABLED=true \
	-e GF_USERS_ALLOW_SIGN_UP=false \
	-e GF_AUTH_DISABLE_LOGIN_FORM=true \
	-e GF_AUTH_ANONYMOUS_ORG_ROLE=Editor \
	$(IMAGE_NAME)

# Stop and remove Grafana container
stop:
	docker stop $(CONTAINER_NAME) || true
	docker rm $(CONTAINER_NAME) || true

# Transform: Import dashboard to Grafana and extract it back via UI (main functionality)
transform: .env build-importer
	./bin/dashboard-importer \
		-mode cycle \
		-input $(INPUT_FILE) \
		-output $(OUTPUT_FILE) \
		-host $(GRAFANA_HOST) \
		-port $(IMPORTER_PORT) \
		-user $(GRAFANA_USER) \
		-pass $(GRAFANA_PASS)
