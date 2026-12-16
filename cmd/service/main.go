package main

import (
	"context"
	"log"
	"net/http"
	"spotsmart/internal/payments"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const natsURL = "nats://nats:4222"

func main() {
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

	publish := func(ctx context.Context, subject, eventID string, payload []byte) error {
		return payments.Publish(ctx, js, subject, eventID, payload)
	}

	mux := http.NewServeMux()
	mux.Handle("POST /webhooks/payments", payments.HandlePaymentWebhook(publish))

	err = http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
