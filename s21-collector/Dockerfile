FROM golang:1.24-alpine AS builder
WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod\
    go mod download
COPY . .

RUN --mount=type=cache,target=/go/pkg/mod  \
    --mount=type=cache,target=/root/.cache/go-build\
    CGO_ENABLED=0 GOOS=linux go build -o /bin/s21-collector ./cmd

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/database ./database
COPY --from=builder /bin/s21-collector .
EXPOSE 50051
CMD ["./s21-collector"]