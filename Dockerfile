# Build stage
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN GOTOOLCHAIN=auto go mod download
COPY . .
RUN GOTOOLCHAIN=auto CGO_ENABLED=0 GOOS=linux go build -o /maisonadrar-api ./cmd/maisonadrar-api
# Run stage
FROM alpine:3.19
RUN apk --no-cache add ca-certificates tzdata wget
WORKDIR /app
COPY --from=builder /maisonadrar-api .
COPY docker-entrypoint.sh .
# Normalize line-endings (CRLF -> LF) then make executable
RUN sed -i 's/\r$//' ./docker-entrypoint.sh && chmod +x ./docker-entrypoint.sh
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD sh -c "wget -qO- http://localhost:${HTTP_PORT:-8080}/health || exit 1"
ENTRYPOINT ["./docker-entrypoint.sh"]
