package internal

import "time"

// Custom rn

type Spot struct {
	Merchant Merchant
	Payments []Payment
	Location string
}

// Merchants

type Merchant struct {
	Id             string    `json:"id"`
	BusinessName   string    `json:"business_name"`
	Country        string    `json:"country"`
	LanguageCode   string    `json:"language_code"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	MainLocationId string    `json:"main_location_id"`
	CreatedAt      time.Time `json:"created_at"`
}

// Payments

type PaymentWebhookEvent struct {
	MerchantID string    `json:"merchant_id"`
	Type       string    `json:"type"`
	EventID    string    `json:"event_id"`
	CreatedAt  time.Time `json:"created_at"`
	Data       EventData `json:"data"`
}

type EventData struct {
	Type   string      `json:"type"`
	ID     string      `json:"id"`
	Object EventObject `json:"object"`
}

type EventObject struct {
	Payment Payment `json:"payment"`
}

type Payment struct {
	ID            string    `json:"id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
	AmountMoney   Money     `json:"amount_money"`
	TotalMoney    Money     `json:"total_money"`
	TipMoney      Money     `json:"tip_money"`
	ApprovedMoney Money     `json:"approved_money"`
	RefundedMoney Money     `json:"refunded_money"`
	Status        string    `json:"status"`
	DelayDuration string    `json:"delay_duration"`
	DelayAction   string    `json:"delay_action"`
	DelayedUntil  time.Time `json:"delayed_until"`
	SourceType    string    `json:"source_type"`
	LocationID    string    `json:"location_id"`
	OrderID       string    `json:"order_id"`
	Capabilities  []string  `json:"capabilities"`
	ReceiptNumber string    `json:"receipt_number"`
	VersionToken  string    `json:"version_token"`
}

type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}
