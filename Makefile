.PHONY: run build test vet fmt docker-up docker-down

run:
	CACHE_PATH=./data/cache.json go run ./cmd/server

build:
	go build -trimpath -ldflags="-s -w" -o bin/iptime-fw-checker ./cmd/server

test:
	go test -v ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

docker-up:
	docker compose up --build

docker-down:
	docker compose down
