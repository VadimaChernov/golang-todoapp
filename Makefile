.PHONY: env-up env-down env-port-forward env-port-close env-cleanup migrate-create migrate-up migrate-down migrate-action
include .env
export

SHELL := /bin/bash

PROJECT_ROOT := $(CURDIR)
export PROJECT_ROOT

env-up:
	docker compose up -d todoapp-postgres

env-down: env-port-close
	docker compose stop todoapp-postgres

env-port-forward:
	@docker compose up -d port-forwarder

env-port-close:
	@docker compose stop port-forwarder

migrate-create:
	@if [ -z "$(seq)" ]; then echo "seq обязателен"; exit 1; fi
	docker compose run --rm todoapp-postgres-migrate \
		create -ext sql -dir /migrations -seq "$(seq)"

migrate-up:
	$(MAKE) migrate-action action=up

migrate-down:
	$(MAKE) migrate-action action=down

env-cleanup:
	
	@read -p "Удалить данные PostgreSQL? [y/N] " ans; \
	if [ "$$ans" = "y" ]; then \
		docker compose stop  todoapp-postgres port-forwarder && \
		rm -rf ${PROJECT_ROOT}/out/pgdata && \
		echo "Данные удалены"; \
	else \
		echo "Отменено"; \
	fi

migrate-action:
	@if [ -z "$(action)" ]; then \
		echo "Отсутствует параметр action"; \
		exit 1; \
	fi
	docker compose run --rm todoapp-postgres-migrate \
		-path /migrations \
		-database "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@todoapp-postgres:5432/$(POSTGRES_DB)?sslmode=disable" \
		"$(action)"

logs-cleanup:
	@read -p "Удалить все log файлы? [y/N] " ans; \
	if [ "$$ans" = "y" ]; then \
		rm -rf ${PROJECT_ROOT}/out/logs && \
		echo "Данные удалены"; \
	else \
		echo "Отменено"; \
	fi

todoapp-run:
	@export LOGGER_FOLDER=$${PROJECT_ROOT}/out/logs && \
	export POSTGRES_HOST=localhost && \
	go mod tidy && \
	go run ${PROJECT_ROOT}/cmd/todoapp/main.go