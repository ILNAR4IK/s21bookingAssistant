ifneq ("$(wildcard .env)","")
	include .env
	export $(shell sed 's/=.*//' .env)
endif

SSH_CMD = ssh $(if $(SSH_KEY), -i $(SSH_KEY)) $(SERVER_USER)@$(SERVER_IP)
RSYNC_CMD = rsync -avz --exclude='.git'

.PHONY: deploy push remote-up check-env

check-env:
ifndef SERVER_IP
	$(error Файл .env не найден)
endif

push:
	@echo "--Отправка файлов на $(SERVER_IP)--"
	$(RSYNC_CMD) ./ $(SERVER_USER)@$(SERVER_IP):$(SERVER_PATH)

remote-up:
	@echo "--Пересборка и запуск контейнеров--"
	$(SSH_CMD) "cd $(SERVER_PATH) && docker compose up -d --build"

deploy: push remote-up