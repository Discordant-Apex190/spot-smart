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
	"time"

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
			log.Printf("invalid event on %s: %v", msg.Subject(), unmarshalErr)
			_ = msg.Term()
			return
		}

		if event.MerchantID == "" || event.EventID == "" {
			log.Printf("event missing merchant or event ID on %s, dropping", msg.Subject())
			_ = msg.Term()
			return
		}

		created := event.CreatedAt
		if created.IsZero() {
			if meta, metaErr := msg.Metadata(); metaErr == nil {
				created = meta.Timestamp
			} else {
				created = time.Now()
			}
		}

		objectName := path.Join(
			"merchants", event.MerchantID, "payments",
			created.UTC().Format("2006/01/02"),
			event.EventID+".json",
		)

		backupErr := backup(ctx, objectName, bytes.NewReader(msg.Data()))

		if backupErr != nil {
			log.Printf("backup failed for %s: %v", event.EventID, backupErr)
			_ = msg.NakWithDelay(30 * time.Second)
			return
		}

		ackErr := msg.Ack()

		if ackErr != nil {
			log.Printf("ack failed for %s: %v", event.EventID, ackErr)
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
