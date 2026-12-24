package payments

import (
	"context"
	"fmt"
	"log"
	"os"
	"spotsmart/clients"
	"spotsmart/internal/migrations"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	streamName   = "PAYMENTS"
	consumerName = "payments-consumer"
)

type ConsumerClient struct {
	nc    *nats.Conn
	js    jetstream.JetStream
	pool  *pgxpool.Pool
	store Storer
	env   string
}

func NewConsumerClient(ctx context.Context) (*ConsumerClient, error) {
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	if err := migrations.Run(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}

	nc, err := nats.Connect(os.Getenv("NATS_URL"))
	if err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to nats: %w", err)
	}

	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		pool.Close()
		return nil, fmt.Errorf("create jetstream: %w", err)
	}

	return &ConsumerClient{
		nc:    nc,
		js:    js,
		pool:  pool,
		store: NewStore(pool),
		env:   os.Getenv("ENV"),
	}, nil
}

// Close releases the NATS connection and the pool. Call it after Consume returns.
func (c *ConsumerClient) Close() {
	c.nc.Close()
	c.pool.Close()
}

// Consume blocks until ctx is canceled, then drains and returns.
func (c *ConsumerClient) Consume(ctx context.Context) error {

	// Turn to case or something later with the actual oauth setup
	if c.env == "dev" {
		sandBoxMerchant, err := clients.NewSquareClient().GetMerchant(ctx)
		if err != nil {
			return err
		}

		err = c.store.SaveMerchant(ctx, sandBoxMerchant)
		if err != nil {
			return err
		}
	}

	consumer, err := c.js.Consumer(ctx, streamName, consumerName)

	if err != nil {
		return fmt.Errorf("consumer: %w", err)
	}

	cc, err := consumer.Consume(func(msg jetstream.Msg) {
		log.Printf("processing %s", msg.Subject())

		if err := c.store.SavePayment(ctx, msg.Data()); err != nil {
			log.Printf("payment save failed: %v", err)
			if err := msg.NakWithDelay(30 * time.Second); err != nil {
				log.Printf("nak failed: %v", err)
			}
			return // don't ack
		}

		if err := msg.Ack(); err != nil {
			log.Printf("ack failed: %v", err)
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
