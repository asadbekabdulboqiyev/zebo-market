# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum* ./
RUN go mod download || true
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/zebo-api ./cmd/api

FROM alpine:3.20
RUN adduser -D -H -u 10001 appuser
WORKDIR /app
COPY --from=builder /bin/zebo-api /app/zebo-api
COPY --from=builder /app/migrations /app/migrations
EXPOSE 8080
USER appuser
ENTRYPOINT ["/app/zebo-api"]
