package payments

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"path"
	"spotsmart/internal"

	"github.com/nats-io/nats.go/jetstream"
)

const backupsConsumer = "payments-backup"

type Backup func(ctx context.Context, objectName string, payload io.Reader) error

func ConsumeBackups(ctx context.Context, js jetstream.JetStream, backup Backup) error {
	consumer, err := js.Consumer(ctx, streamName, backupsConsumer)
	if err != nil {
		return fmt.Errorf("consumer: %w", err)
	}

	cc, err := consumer.Consume(func(msg jetstream.Msg) {
		var event internal.PaymentWebhookEvent

		unmarshalErr := json.Unmarshal(msg.Data(), &event)
		if unmarshalErr != nil {
			log.Printf("Invalid event: %v", unmarshalErr)
			_ = msg.Term()
			return
		}

		objectName := path.Join(
			"merchants", event.MerchantID, "payments",
			event.CreatedAt.UTC().Format("2006/01/02"),
			event.EventID+".json",
		)

		backupErr := backup(ctx, objectName, bytes.NewReader(msg.Data()))
		if backupErr != nil {
			log.Printf("Backup failed: %v", backupErr)
			_ = msg.Nak()
			return
		}

		err = msg.Ack()
		if err != nil {
			log.Printf("Ack failed: %v", err)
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
