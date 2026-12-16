package internal

import "time"

// Custom rn

type Spot struct {
	Merchant Merchant
	Orders   []BatchOrders
	Location string
}

// Orders

type BatchOrders struct {
	Orders Orders
}

type Orders struct {
	Id          string     `json:"id"`
	LocationId  string     `json:"location_id"`
	ReferenceId string     `json:"reference_id"`
	LineItems   LineItems  `json:"line_items"`
	TotalMoney  TotalMoney `json:"total_money"`
}

type LineItems []struct {
	Uid            string         `json:"uid"`
	Name           string         `json:"name"`
	Quantity       string         `json:"quantity"`
	BasePriceMoney BasePriceMoney `json:"base_price_money"`
	TotalMoney     TotalMoney     `json:"total_money"`
}

type BasePriceMoney struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
}

type TotalMoney struct {
	Amount   int    `json:"amount"`
	Currency string `json:"currency"`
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
	ID             string         `json:"id"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	AmountMoney    Money          `json:"amount_money"`
	TotalMoney     Money          `json:"total_money"`
	ApprovedMoney  Money          `json:"approved_money"`
	Status         string         `json:"status"`
	DelayDuration  string         `json:"delay_duration"`
	DelayAction    string         `json:"delay_action"`
	DelayedUntil   time.Time      `json:"delayed_until"`
	SourceType     string         `json:"source_type"`
	CardDetails    CardDetails    `json:"card_details"`
	LocationID     string         `json:"location_id"`
	OrderID        string         `json:"order_id"`
	RiskEvaluation RiskEvaluation `json:"risk_evaluation"`
	Capabilities   []string       `json:"capabilities"`
	ReceiptNumber  string         `json:"receipt_number"`
	VersionToken   string         `json:"version_token"`
}

type Money struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

type CardDetails struct {
	Status               string              `json:"status"`
	Card                 Card                `json:"card"`
	EntryMethod          string              `json:"entry_method"`
	CvvStatus            string              `json:"cvv_status"`
	AvsStatus            string              `json:"avs_status"`
	StatementDescription string              `json:"statement_description"`
	CardPaymentTimeline  CardPaymentTimeline `json:"card_payment_timeline"`
}

type Card struct {
	CardBrand   string `json:"card_brand"`
	Last4       string `json:"last_4"`
	ExpMonth    int    `json:"exp_month"`
	ExpYear     int    `json:"exp_year"`
	Fingerprint string `json:"fingerprint"`
	CardType    string `json:"card_type"`
	PrepaidType string `json:"prepaid_type"`
	Bin         string `json:"bin"`
}

type CardPaymentTimeline struct {
	AuthorizedAt time.Time `json:"authorized_at"`
}

type RiskEvaluation struct {
	CreatedAt time.Time `json:"created_at"`
	RiskLevel string    `json:"risk_level"`
}
