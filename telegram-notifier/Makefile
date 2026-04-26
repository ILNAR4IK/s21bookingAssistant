.PHONY: run build proto clean db-up

db-up:
	psql $(DB_URL) -f database/database_up.sql


clean:
	rm -rf $(GEN_DIR)/*

run: proto
	docker-compose up -d

re:
	clear
	docker compose up -d --build notifier-telegram

build: proto
	go build -o bin/$(BINARY_NAME) main.go
