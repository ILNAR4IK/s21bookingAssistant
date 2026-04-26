.PHONY: run build proto clean db-up

PROTO_DIR = proto
GEN_DIR = internal/pb
BINARY_NAME = rocket

proto:
	@mkdir -p $(GEN_DIR)
	protoc --proto_path=$(PROTO_DIR) \
		--go_out=$(GEN_DIR)  \
		--go-grpc_out=$(GEN_DIR)  \
		$(PROTO_DIR)/*.proto
	@echo "Proto generated in $(GEN_DIR)"


clean:
	rm -rf $(GEN_DIR)/*

run: proto
	docker-compose up -d

re:
	clear
	docker compose up -d --build booking-manager

build: proto
	go build -o bin/$(BINARY_NAME) main.go
