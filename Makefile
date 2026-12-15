-include .env
export

export PROJECT_ROOT=$(shell pwd)

run: build ## Запуск приложения
	@./bin/cmd

build: ## Cборка бинарного файла
	@go build -o bin/ ./...

clean: ## Удалить артефакты сборки
	rm -rf bin logs out

db-run: ## Запуск docker compose
	@echo "PROJECT_ROOT=$(PROJECT_ROOT)" > .env
	docker compose up -d

sqlc-gen: ## Генерация sqlc
	sqlc generate -f ${PROJECT_ROOT}/db/sqlc.yml

migrate-create: ## Создать мииграцию
	@if [ -z "$(seq)" ]; then \
		echo "Отсутствует необходимый параметр seq. Пример: make migrate-create seq=init"; \
		exit 1; \
	fi; \
		migrate create \
		-ext sql \
		-dir ${PROJECT_ROOT}/db/migrations \
		-seq "$(seq)"


.PHONY: run build clean db-run sqlc-gen migrate-create help

help:
	@grep -E '^[a-zA-Z_0-9_-]+:.*?## .*$$' Makefile | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[32m%-20s\033[0m\033[37m%s\033[0m\n", $$1, $$2}'