# Pintasan perintah. Di Windows tanpa make, salin perintah di bawah ke Git Bash.
.PHONY: jalan test test-go test-fe build-fe build

jalan:
	go run ./cmd/izin

test: test-go test-fe

test-go:
	go test -race ./...

test-fe:
	cd frontend && npm test

build-fe:
	cd frontend && npm ci && npm run build

build: build-fe
	go build -o bin/izin ./cmd/izin
