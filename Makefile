APP=tg-bot-relay
CONFIG?=configs/config.dev.yaml

.PHONY: help run cron build tidy test vet docker-up docker-down

help:
	@echo "make run         - 启动 HTTP 服务"
	@echo "make cron        - 启动定时任务"
	@echo "make build       - 编译 server / cron 到 bin/"
	@echo "make tidy        - go mod tidy"
	@echo "make test        - go test ./..."
	@echo "make vet         - go vet ./..."
	@echo "make docker-up   - 用 Docker 启动 MySQL / Redis / server / cron"
	@echo "make docker-down - 停止 compose 服务"

run:
	go run ./cmd/server -config $(CONFIG)

cron:
	go run ./cmd/cron -config $(CONFIG)

build:
	mkdir -p bin
	go build -o bin/$(APP) ./cmd/server
	go build -o bin/$(APP)-cron ./cmd/cron

tidy:
	go mod tidy

test:
	go test ./...

vet:
	go vet ./...

docker-up:
	docker compose --profile app up --build -d

docker-down:
	docker compose --profile app down
