.DEFAULT_GOAL := help

MISE ?= mise
DAEMON ?= api

.PHONY: help install deps hooks start stop status logs preview generate generate-check lint format typecheck test test-e2e build check

help:
	@printf '%s\n' \
	  'make install          Установить инструменты и зависимости' \
	  'make deps             Установить зависимости проекта' \
	  'make hooks            Подключить Git-хуки через hk' \
	  'make start            Запустить бекенд и фронтенд' \
	  'make status           Показать состояние серверов' \
	  'make logs             Показать логи API (DAEMON=web для фронтенда)' \
	  'make stop             Остановить серверы' \
	  'make build            Собрать бекенд и фронтенд' \
	  'make preview          Открыть предпросмотр сборки фронтенда' \
	  'make generate         Обновить OpenAPI и сгенерированный код' \
	  'make generate-check   Проверить сгенерированный код' \
	  'make lint             Запустить линтеры' \
	  'make format           Отформатировать фронтенд' \
	  'make typecheck        Проверить типы фронтенда' \
	  'make test             Запустить HTTP-тесты' \
	  'make test-e2e         Запустить сценарии в Chromium' \
	  'make check            Выполнить все проверки'

install:
	$(MISE) trust
	$(MISE) install

hooks:
	$(MISE) exec -- hk install --mise

start stop status:
	$(MISE) daemons $@

logs:
	$(MISE) daemons logs "$(DAEMON)"

preview:
	$(MISE) exec -- npm run preview --workspace frontend

deps generate lint typecheck test test-e2e build check:
	$(MISE) run $@

generate-check:
	$(MISE) run generate:check

format:
	$(MISE) exec -- npm run format --workspace frontend
