# syntax=docker/dockerfile:1
FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /out/api /app/api
COPY migrations /app/migrations
RUN mkdir -p /app/storage/uploads

EXPOSE 8080
ENTRYPOINT ["/app/api"]
