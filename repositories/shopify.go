package repositories

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"Notifier/models"
)

type ShopifyClient struct {
	url string
}

func NewShopifyClient() *ShopifyClient {
	return &ShopifyClient{
		url: "https://creations.mattel.com/collections/hot-wheels-red-line-club/products.json?limit=250",
	}
}

func (c *ShopifyClient) FetchProducts() ([]models.Product, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Get(c.url)
	if err != nil {
		return nil, fmt.Errorf("http get: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}

	var data struct {
		Products []models.Product `json:"products"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("json decode: %w", err)
	}

	return data.Products, nil
}
