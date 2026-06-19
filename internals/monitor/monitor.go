package monitor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const collectionURL = "https://creations.mattel.com/collections/hot-wheels-red-line-club/products.json?limit=250"

type Product struct {
	ID       int64     `json:"id"`
	Title    string    `json:"title"`
	Handle   string    `json:"handle"`
	Variants []Variant `json:"variants"`
	Images   []Image   `json:"images"`
}

type Variant struct {
	Price string `json:"price"`
}

type Image struct {
	Src string `json:"src"`
}

type response struct {
	Products []Product `json:"products"`
}

func FetchProducts() ([]Product, error) {
	client := &http.Client{Timeout: 30 * time.Second}

	resp, err := client.Get(collectionURL)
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

	var data response
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("json decode: %w", err)
	}

	return data.Products, nil
}

func (p Product) Price() string {
	if len(p.Variants) > 0 {
		return p.Variants[0].Price
	}
	return ""
}

func (p Product) ImageURL() string {
	if len(p.Images) > 0 {
		return p.Images[0].Src
	}
	return ""
}

func (p Product) URL() string {
	return fmt.Sprintf("https://creations.mattel.com/products/%s", p.Handle)
}
