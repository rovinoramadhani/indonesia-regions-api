PORT ?= 8080
IMAGE := indonesia-regions-api:latest

.PHONY: run build test docker-build deploy undeploy logs status

run:
	PORT=$(PORT) go run .

build:
	go build -o bin/indonesia-regions-api .

test:
	go test ./...

docker-build:
	docker build -t $(IMAGE) .

# Build ulang dan jalankan sebagai service (restart otomatis).
deploy:
	docker compose up -d --build

undeploy:
	docker compose down

logs:
	docker compose logs -f

status:
	docker compose ps
