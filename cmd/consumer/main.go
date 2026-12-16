package main

import (
	"context"
	"log"
	"os/signal"
	"spotsmart/internal/payments"
	"syscall"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const natsURL = "nats://nats:4222"

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	// Connect to NATS
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	// Initialize JetStream
	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}

	// Start consuming messages
	log.Println("Starting payment consumer...")

	err = payments.Consume(ctx, js)
	if err != nil {
		log.Printf("Consumer stopped with error: %v", err)
	}
}
