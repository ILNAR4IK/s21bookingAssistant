.PHONY: run build proto clean db-up
PROTO_DIR = proto
GEN_DIR = internal/pb

db-up:
	psql $(DB_URL) -f database/database_up.sql


clean:
	rm -rf $(GEN_DIR)/*

run: proto
	docker-compose up -d


proto:
	@mkdir -p $(GEN_DIR)
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=$(GEN_DIR)  \
		--go-grpc_out=$(GEN_DIR)  \
		$(PROTO_DIR)/*.proto
	@echo "Proto generated in $(GEN_DIR)"

re:
	clear
	docker compose up -d --build notifier-telegram

build: proto
	go build -o bin/$(BINARY_NAME) main.go
