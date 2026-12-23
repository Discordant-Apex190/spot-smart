package main

import (
	"context"
	"log"
	"os/signal"
	"spotsmart/internal/payments"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	consumerClient, err := payments.NewConsumerClient(ctx)
	if err != nil {
		log.Fatalf("Error starting consumer client: %v", err)
	}
	defer consumerClient.Close()

	// Start consuming messages
	log.Println("Starting payment consumer...")

	err = consumerClient.Consume(ctx)
	if err != nil {
		log.Printf("Consumer stopped with error: %v", err)
	}
}
