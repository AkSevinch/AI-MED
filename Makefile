COMPOSE ?= docker compose

.DEFAULT_GOAL := help

.PHONY: help up down restart logs ps build clean

help:
	@printf '%s\n' \
	  'AI MED — Docker' \
	  '' \
	  '  make up       собрать и запустить (http://localhost:3000)' \
	  '  make down     остановить и удалить контейнеры (данные сохраняются)' \
	  '  make restart  перезапустить контейнеры' \
	  '  make logs     логи всех сервисов' \
	  '  make ps       статус сервисов' \
	  '  make build    собрать образы без запуска' \
	  '  make clean    удалить контейнеры и данные (БД и uploads)'

up:
	$(COMPOSE) up --build -d --wait
	@echo "AI MED запущен: http://localhost:$$($(COMPOSE) port frontend 3000 | head -1 | sed 's/.*://')"

down:
	$(COMPOSE) down

restart:
	$(COMPOSE) restart

logs:
	$(COMPOSE) logs -f --tail=200

ps:
	$(COMPOSE) ps

build:
	$(COMPOSE) build

clean:
	$(COMPOSE) down -v
