-include .env
export

export PROJECT_ROOT=$(shell pwd)

run: build
	@./bin/cmd

build:
	@go build -o bin/ ./...

clean:
	rm -rf bin logs

db-run:
	docker compose up -d



