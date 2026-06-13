// Package worker provides background job processing with asynq (Redis).
// Run as a separate process: go run ./cmd/maisonadrar-worker
package worker

import (
	"context"
	"log"

	"github.com/hibiken/asynq"
)

const (
	QueueDefault = "default"
	TypeSendEmail = "email:send"
	TypeOrderPaid  = "order:paid"
)

// NewServer creates an asynq server for processing tasks.
func NewServer(redisAddr string) *asynq.Server {
	return asynq.NewServer(
		asynq.RedisClientOpt{Addr: redisAddr},
		asynq.Config{Concurrency: 5},
	)
}

// RegisterHandlers registers task handlers.
func RegisterHandlers(mux *asynq.ServeMux) {
	mux.HandleFunc(TypeSendEmail, handleSendEmail)
	mux.HandleFunc(TypeOrderPaid, handleOrderPaid)
}

func handleSendEmail(ctx context.Context, t *asynq.Task) error {
	log.Printf("worker: send email task (payload=%s)", t.Payload())
	return nil
}

func handleOrderPaid(ctx context.Context, t *asynq.Task) error {
	log.Printf("worker: order paid task (payload=%s)", t.Payload())
	return nil
}
