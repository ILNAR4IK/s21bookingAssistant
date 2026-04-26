.PHONY: run build proto clean db-up

PROTO_DIR = proto
GEN_DIR = internal/pb
BINARY_NAME = booking-manager
DB_URL = postgres://user:password@booking-postgres:5432/booking_db?sslmode=disable

proto:
	@mkdir -p $(GEN_DIR)
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=$(GEN_DIR)  \
		--go-grpc_out=$(GEN_DIR)  \
		$(PROTO_DIR)/*.proto
	@echo "Proto generated in $(GEN_DIR)"

db-up:
	psql postgres://user:password@localhost:5432/postgres?sslmode=disable -c  \
		"CREATE DATABASE booking_db;"
	psql $(DB_URL) -f database/database_up.sql


clean:
	rm -rf $(GEN_DIR)/*

run: proto
	docker-compose up -d

re:
	clear
	docker compose up -d --build booking-manager

build: proto
	go build -o bin/$(BINARY_NAME) main.go
