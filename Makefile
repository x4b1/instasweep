.PHONY: run build test lint

# Installs packages when the lockfile changes, builds the frontend, starts the app.
run: web/node_modules/.package-lock.json
	cd web && npm run build
	go run ./cmd/instasweep

build: web/node_modules/.package-lock.json
	cd web && npm run build
	go build -o bin/ ./cmd/instasweep

test:
	go test -race ./...

lint:
	golangci-lint run

web/node_modules/.package-lock.json: web/package-lock.json
	cd web && npm ci
