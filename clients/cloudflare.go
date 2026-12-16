package clients

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

type CloudFlareClient struct {
	webclient  http.Client
	auth       string
	accountId  string
	bucketName string
}

func NewCloudFlareClient() *CloudFlareClient {
	return &CloudFlareClient{
		webclient:  *http.DefaultClient,
		auth:       os.Getenv("CLOUDFLARE_API_TOKEN"),
		accountId:  os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
		bucketName: os.Getenv("CLOUDFLARE_BUCKET_NAME"),
	}
}

func (c CloudFlareClient) PutObject(ctx context.Context, objectName string, payload io.Reader) error {
	fullURL, err := url.JoinPath(
		"https://api.cloudflare.com/client/v4/accounts",
		c.accountId,
		"r2/buckets",
		c.bucketName,
		"objects",
		objectName,
	)
	if err != nil {
		return err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPut,
		fullURL,
		payload,
	)
	if err != nil {
		return err
	}

	request.Header.Set("Authorization", "Bearer "+c.auth)
	request.Header.Set("Content-Type", "application/json")

	response, err := c.webclient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf(
			"cloudflare upload failed: status %d",
			response.StatusCode,
		)
	}

	return nil
}
