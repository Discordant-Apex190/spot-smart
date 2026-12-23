package clients

import (
	"net/http"
	"os"
)

const batchOrdersUrl = "https://connect.squareup.com/v2/orders/batch-retrieve"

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

// func (c SquareClient) RetrieveOrders(ctx context.Context, orders []string) (internal.BatchOrders, error) {
// 	if len(orders) == 0 {
// 		return internal.BatchOrders{}, nil
// 	}

// 	orderForRequest := strings.NewReader(strings.Join(orders, ","))
// 	request, err := http.NewRequestWithContext(ctx, http.MethodPost, batchOrdersUrl, orderForRequest)
// 	if err != nil {
// 		return internal.BatchOrders{}, err
// 	}
// 	request.Header.Set("Authorization", c.auth)
// 	request.Header.Set("Content-Type", "application/json")

// 	response, err := c.webclient.Do(request)
// 	if err != nil {
// 		return internal.BatchOrders{}, err
// 	}
// 	defer response.Body.Close()

// 	if response.StatusCode != http.StatusOK {
// 		return internal.BatchOrders{}, fmt.Errorf("unexpected status code: %d", response.StatusCode)
// 	}

// 	responseBody, err := io.ReadAll(response.Body)
// 	if err != nil {
// 		return internal.BatchOrders{}, err
// 	}

// 	var batchOrders internal.BatchOrders

// 	err = json.Unmarshal(responseBody, &batchOrders)
// 	if err != nil {
// 		return internal.BatchOrders{}, err
// 	}

// 	return batchOrders, nil

// }
