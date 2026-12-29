PROTO_DIR := proto
PROTO_FILES := $(shell find $(PROTO_DIR) -name '*.proto')
export PATH := $(HOME)/go/bin:$(PATH)

.PHONY: proto build run test

proto:
	protoc -I $(PROTO_DIR) \
		--go_out=. --go_opt=module=indonesia-regions-api \
		--go-grpc_out=. --go-grpc_opt=module=indonesia-regions-api \
		$(PROTO_FILES)

build:
	go build -o bin/indonesia-regions-api .

run:
	go run .

test:
	go test ./...

# ---- deploy (Docker) ----
IMAGE := indonesia-regions-api:latest

.PHONY: docker-build deploy undeploy logs status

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
