.PHONY: run build proto clean db-up

PROTO_DIR = proto
GEN_DIR = internal/pb
BINARY_NAME = s21-collector
DB_URL = postgres://user:password@collector-db:5432/postgres?sslmode=disable

proto:
	@mkdir -p $(GEN_DIR)
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=$(GEN_DIR)  \
		--go-grpc_out=$(GEN_DIR)  \
		$(PROTO_DIR)/*.proto
	@echo "Proto generated in $(GEN_DIR)"

db-up:
	psql postgres://user:password@localhost:5433/postgres?sslmode=disable  \
		-c "CREATE DATABASE collector_db;"
	psql $(DB_URL) -f database/database_up.sql


clean:
	rm -rf $(GEN_DIR)/*

run: proto
	docker-compose up -d

re:
	clear
	docker compose up -d --build s21-collector
	docker compose up -d --build collector-db

build: proto
	go build -o bin/$(BINARY_NAME) main.go
