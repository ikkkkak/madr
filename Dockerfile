FROM golang:1.24 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmd/maisonadrar-api

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/server .

EXPOSE 4000

ENV PORT=4000

CMD ["./server"]