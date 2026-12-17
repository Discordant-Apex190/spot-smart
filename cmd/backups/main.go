package main

import (
	"context"
	"io"
	"log"
	"os"
	"os/signal"
	"spotsmart/clients"
	"spotsmart/internal/payments"
	"syscall"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	natsURL := os.Getenv("NATS_URL")
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}

	cfClient := clients.NewCloudFlareClient()

	backup := func(ctx context.Context, objectName string, payload io.Reader) error {
		return cfClient.PutObject(ctx, objectName, payload)
	}

	log.Println("Starting backup consumer...")

	err = payments.ConsumeBackups(ctx, js, backup)
	if err != nil {
		log.Printf("Consumer stopped with error: %v", err)
	}
}
