package repositories

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"Notifier/models"
)

func TestShopifyClient_FetchProducts_Success(t *testing.T) {
	products := []models.Product{
		{
			ID:    1,
			Title: "Test Car",
			Handle: "test-car",
			Variants: []models.Variant{{Price: "29.99"}},
			Images: []models.Image{{Src: "https://example.com/img.jpg"}},
		},
	}
	body, _ := json.Marshal(map[string]any{"products": products})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	defer server.Close()

	client := &ShopifyClient{url: server.URL}
	result, err := client.FetchProducts()
	if err != nil {
		t.Fatal("FetchProducts() returned error:", err)
	}
	if len(result) != 1 {
		t.Fatalf("got %d products, want 1", len(result))
	}
	if result[0].Title != "Test Car" {
		t.Errorf("Title = %q, want %q", result[0].Title, "Test Car")
	}
}

func TestShopifyClient_FetchProducts_Non200(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := &ShopifyClient{url: server.URL}
	_, err := client.FetchProducts()
	if err == nil {
		t.Fatal("expected error for 500 status, got nil")
	}
}

func TestShopifyClient_FetchProducts_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`not json`))
	}))
	defer server.Close()

	client := &ShopifyClient{url: server.URL}
	_, err := client.FetchProducts()
	if err == nil {
		t.Fatal("expected error for invalid JSON, got nil")
	}
}

func TestShopifyClient_FetchProducts_NoProducts(t *testing.T) {
	body, _ := json.Marshal(map[string]any{"products": []models.Product{}})

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(body)
	}))
	defer server.Close()

	client := &ShopifyClient{url: server.URL}
	result, err := client.FetchProducts()
	if err != nil {
		t.Fatal("FetchProducts() returned error:", err)
	}
	if len(result) != 0 {
		t.Errorf("got %d products, want 0", len(result))
	}
}
