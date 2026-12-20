package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"spotsmart/internal/payments"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

func main() {
	// Connect to NATS
	natsURL := os.Getenv("NATS_URL")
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

	// Will throw into a handler file with some others later
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	err = http.ListenAndServe(":8085", mux)
	if err != nil {
		log.Fatal(err)
	}
}
