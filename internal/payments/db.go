package payments

import (
	"context"
	"encoding/json"
	"fmt"
	"spotsmart/internal"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const upsertPayment = `
INSERT INTO payments (
    payment_id, merchant_id, location_id, order_id, status,
    amount_cents, tip_cents, total_cents, refunded_cents, currency,
    created_at, updated_at
) VALUES (
    $1, $2, $3, NULLIF($4, ''), $5, $6, $7, $8, $9, $10, $11, $12
)
ON CONFLICT (payment_id) DO UPDATE SET
    order_id       = EXCLUDED.order_id,
    status         = EXCLUDED.status,
    amount_cents   = EXCLUDED.amount_cents,
    tip_cents      = EXCLUDED.tip_cents,
    total_cents    = EXCLUDED.total_cents,
    refunded_cents = EXCLUDED.refunded_cents,
    updated_at     = EXCLUDED.updated_at
WHERE EXCLUDED.updated_at >= payments.updated_at`

const insertMerchant = `
INSERT INTO merchants (
	merchant_id, business_name, status, currency, main_location_id
) VALUES (
 $1, $2, $3, $4, $5
)
ON CONFLICT (merchant_id) DO NOTHING
`

type Storer interface {
	SavePayment(ctx context.Context, raw json.RawMessage) error
	SaveMerchant(ctx context.Context, merchant internal.Merchant) error
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) SavePayment(ctx context.Context, raw json.RawMessage) error {
	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})

	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	var p internal.PaymentWebhookEvent
	if err := json.Unmarshal(raw, &p); err != nil {
		return fmt.Errorf("decode payment: %w", err)
	}

	_, err = s.pool.Exec(
		ctx,
		upsertPayment,
		p.Data.Object.Payment.ID,
		p.MerchantID,
		p.Data.Object.Payment.LocationID,
		p.Data.Object.Payment.OrderID,
		p.Data.Object.Payment.Status,
		p.Data.Object.Payment.AmountMoney.Amount,
		p.Data.Object.Payment.TipMoney.Amount,
		p.Data.Object.Payment.TotalMoney.Amount,
		p.Data.Object.Payment.RefundedMoney.Amount,
		p.Data.Object.Payment.AmountMoney.Currency,
		p.Data.Object.Payment.CreatedAt,
		p.Data.Object.Payment.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("save payment %s: %w", p.Data.Object.Payment.ID, err)
	}
	return nil

}

func (s *Store) SaveMerchant(ctx context.Context, merchant internal.Merchant) error {
	_, err := s.pool.Exec(
		ctx,
		insertMerchant,
		merchant.Id,
		merchant.BusinessName,
		merchant.Status,
		merchant.Currency,
		merchant.MainLocationId,
	)

	if err != nil {
		return fmt.Errorf("save merchant %s: %w", merchant.Id, err)
	}
	return nil

}
