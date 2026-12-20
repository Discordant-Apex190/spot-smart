package payments

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"spotsmart/internal"
)

type Publisher func(ctx context.Context, subject, eventID string, payload []byte) error

// HandlePaymentWebhook processes a verified webhook payload.
func HandlePaymentWebhook(publish Publisher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		if !verifySignature(r.Header.Get("x-square-hmacsha256-signature"), body) {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		var event internal.PaymentWebhookEvent
		err = json.Unmarshal(body, &event)
		if err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}

		if event.EventID == "" {
			http.Error(w, "Missing event ID", http.StatusBadRequest)
			return
		}

		var subject string
		switch event.Type {
		case "payment.created":
			subject = "payments.created"

		case "payment.updated":
			subject = "payments.updated"

		default:
			log.Printf("Ignoring unsupported event type: %s", event.Type)
			w.WriteHeader(http.StatusOK)
			return
		}

		err = publish(r.Context(), subject, event.EventID, body)
		if err != nil {
			log.Printf("Error publishing event: %v", err)
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}

// verifySignature checks the HMAC-SHA256 signature against the body.
func verifySignature(signature string, body []byte) bool {
	secret := os.Getenv("SQUARE_WEBHOOK_SIGNATURE_KEY")
	url := os.Getenv("SQUARE_WEBHOOK_URL")

	if signature == "" || secret == "" || url == "" {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(url))
	mac.Write(body)

	expected := base64.StdEncoding.EncodeToString(mac.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expected))
}
