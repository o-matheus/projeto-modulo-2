GOCACHE ?= /tmp/go-build-cache
TOOLS_DIR ?= $(CURDIR)/.bin
MIGRATE ?= $(TOOLS_DIR)/migrate
MIGRATE_VERSION ?= v4.19.1

.PHONY: help up down install-migrate migrate-up migrate-down run test fmt

help:
	@printf "Comandos disponíveis:\n"
	@printf "make up - Inicia o banco de dados\n"
	@printf "make down - Para o banco de dados\n"
	@printf "make install-migrate - Instala a ferramenta de migrations\n"
	@printf "make migrate-up - Executa as migrations\n"
	@printf "make migrate-down - Desfaz as migrations\n"

up:
	@docker compose up -d
