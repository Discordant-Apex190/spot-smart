package payments

import (
	"context"
	"fmt"
	"log"

	"github.com/nats-io/nats.go/jetstream"
)

const (
	streamName   = "PAYMENTS"
	consumerName = "payments-consumer"
)

// Consume blocks until ctx is canceled, then drains and returns.
func Consume(ctx context.Context, js jetstream.JetStream) error {

	consumer, err := js.Consumer(ctx, streamName, consumerName)

	if err != nil {
		return fmt.Errorf("consumer: %w", err)
	}

	cc, err := consumer.Consume(func(msg jetstream.Msg) {
		log.Printf("processing %s", msg.Subject())

		ackErr := msg.Ack()
		if ackErr != nil {
			log.Printf("ack failed: %v", ackErr)
		}
	})
	if err != nil {
		return fmt.Errorf("consume: %w", err)
	}

	<-ctx.Done()
	cc.Drain()
	<-cc.Closed()
	return nil
}
