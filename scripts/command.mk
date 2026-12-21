.PHONY: generate mock test cov up down

generate:
	powershell -ExecutionPolicy Bypass -File ./scripts/generate.ps1

mock:
	mockery

test:
	go test ./...

cov:
	go test -cover ./...

up:
	docker compose up --build -d

down:
	docker compose down -v