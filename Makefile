
CONTAINER_NAME ?= grafana-helper
GRAFANA_PORT ?= 13000
IMAGE_NAME ?= grafana/grafana:latest

# Dashboard importer configuration variables
INPUT_FILE ?= 
OUTPUT_FILE ?= 
DASHBOARD_NAME ?= 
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


build-importer:
	go build -o bin/dashboard-importer ./cmd/dashboard-importer

start:
	docker run -d -p $(GRAFANA_PORT):3000 --name=$(CONTAINER_NAME) $(IMAGE_NAME)

transform: .env build-importer
	@./bin/dashboard-importer \
		-input $(INPUT_FILE) \
		-output $(OUTPUT_FILE) \
		$(if $(DASHBOARD_NAME),-name "$(DASHBOARD_NAME)") \
		-host $(GRAFANA_HOST) \
		-port $(IMPORTER_PORT) \
		-user $(GRAFANA_USER) \
		-pass $(GRAFANA_PASS)

clean: 
	docker stop $(CONTAINER_NAME) || true
	docker rm $(CONTAINER_NAME) || true
	rm -rf bin/ $(OUTPUT_FILE)

