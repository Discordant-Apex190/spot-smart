package payments

import (
	"context"
	"fmt"
	"log"

	"github.com/nats-io/nats.go/jetstream"
)

// Publish handles data getting passed into jetstream for the payment webhooks
func Publish(ctx context.Context, js jetstream.JetStream, subject string, eventID string, payload []byte) error {
	ack, err := js.Publish(
		ctx,
		subject,
		payload,
		jetstream.WithMsgID(eventID),
	)
	if err != nil {
		return fmt.Errorf("publish payment: %w", err)
	}

	log.Printf("Published to %s, sequence %d", ack.Stream, ack.Sequence)
	return nil
}
