package clients

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"spotsmart/internal"
)

const sandboxGetMerchantUrl = "https://connect.squareupsandbox.com/v2/merchants/me"

type SquareClient struct {
	webclient http.Client
	auth      string
}

func NewSquareClient() *SquareClient {
	return &SquareClient{
		webclient: *http.DefaultClient,
		auth:      os.Getenv("SQUARE_BEARER"),
	}
}

func (c *SquareClient) GetMerchant(ctx context.Context) (internal.Merchant, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, sandboxGetMerchantUrl, nil)
	if err != nil {
		return internal.Merchant{}, err
	}

	request.Header.Set("Authorization", "Bearer "+c.auth)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.webclient.Do(request)
	if err != nil {
		return internal.Merchant{}, err
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return internal.Merchant{}, fmt.Errorf("get merchant: unexpected HTTP status %d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return internal.Merchant{}, err
	}

	var result struct {
		Merchant internal.Merchant `json:"merchant"`
	}
	err = json.Unmarshal(body, &result)
	if err != nil {
		return internal.Merchant{}, err
	}

	if result.Merchant.Id == "" {
		return internal.Merchant{}, fmt.Errorf("get merchant: response missing merchant ID")
	}

	return result.Merchant, nil
}
