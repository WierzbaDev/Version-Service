FROM golang:1.25-alpine AS builder
LABEL authors="mateuszwierzbianski"

RUN apk add --no-cache git build-base

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o version-service ./cmd/api

FROM alpine:latest

RUN apk add --no-cache sqlite

WORKDIR /app

COPY --from=builder /app/version-service .
COPY --from=builder /app/app_versions.db .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8090

CMD ["./version-service"]

