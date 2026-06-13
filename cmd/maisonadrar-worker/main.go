package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/hibiken/asynq"
	"github.com/maison-adrar/maison-adrar-server/internal/worker"
)

func main() {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	srv := worker.NewServer(addr)
	mux := asynq.NewServeMux()
	worker.RegisterHandlers(mux)

	go func() {
		log.Println("worker: starting")
		if err := srv.Run(mux); err != nil {
			log.Fatal(err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("worker: shutting down")
	srv.Shutdown()
}
