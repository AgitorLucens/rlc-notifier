package models

import "testing"

func TestPrice_Empty(t *testing.T) {
	p := Product{}
	if got := p.Price(); got != "" {
		t.Errorf("Price() = %q, want empty", got)
	}
}

func TestPrice_SingleVariant(t *testing.T) {
	p := Product{Variants: []Variant{{Price: "31.99"}}}
	if got := p.Price(); got != "31.99" {
		t.Errorf("Price() = %q, want %q", got, "31.99")
	}
}

func TestPrice_FirstVariant(t *testing.T) {
	p := Product{Variants: []Variant{{Price: "29.99"}, {Price: "39.99"}}}
	if got := p.Price(); got != "29.99" {
		t.Errorf("Price() = %q, want %q", got, "29.99")
	}
}

func TestImageURL_Empty(t *testing.T) {
	p := Product{}
	if got := p.ImageURL(); got != "" {
		t.Errorf("ImageURL() = %q, want empty", got)
	}
}

func TestImageURL_Single(t *testing.T) {
	p := Product{Images: []Image{{Src: "https://example.com/img.jpg"}}}
	if got := p.ImageURL(); got != "https://example.com/img.jpg" {
		t.Errorf("ImageURL() = %q, want %q", got, "https://example.com/img.jpg")
	}
}

func TestURL(t *testing.T) {
	p := Product{Handle: "hot-wheels-rlc-2025-camaro"}
	want := "https://creations.mattel.com/products/hot-wheels-rlc-2025-camaro"
	if got := p.URL(); got != want {
		t.Errorf("URL() = %q, want %q", got, want)
	}
}

func TestReleaseDate_ExactMatch(t *testing.T) {
	p := Product{BodyHTML: "Release Date: December 15, 2025"}
	if got := p.ReleaseDate(); got != "December 15, 2025" {
		t.Errorf("ReleaseDate() = %q, want %q", got, "December 15, 2025")
	}
}

func TestReleaseDate_ColonVariations(t *testing.T) {
	p := Product{BodyHTML: "Launch Date: January 10, 2026"}
	if got := p.ReleaseDate(); got != "January 10, 2026" {
		t.Errorf("ReleaseDate() = %q, want %q", got, "January 10, 2026")
	}
}

func TestReleaseDate_NoColon(t *testing.T) {
	p := Product{BodyHTML: "Release Date February 5, 2025"}
	if got := p.ReleaseDate(); got != "February 5, 2025" {
		t.Errorf("ReleaseDate() = %q, want %q", got, "February 5, 2025")
	}
}

func TestReleaseDate_TrailingPeriod(t *testing.T) {
	p := Product{BodyHTML: "Release Date: March 1, 2025."}
	if got := p.ReleaseDate(); got != "March 1, 2025" {
		t.Errorf("ReleaseDate() = %q, want %q", got, "March 1, 2025")
	}
}

func TestReleaseDate_LaunchesKeyword(t *testing.T) {
	p := Product{BodyHTML: "Coming Soon! Launches March 2026"}
	if got := p.ReleaseDate(); got != "Launches March 2026" {
		t.Errorf("ReleaseDate() = %q, want %q", got, "Launches March 2026")
	}
}

func TestReleaseDate_NoDate(t *testing.T) {
	p := Product{BodyHTML: "Some description without any date info"}
	if got := p.ReleaseDate(); got != "" {
		t.Errorf("ReleaseDate() = %q, want empty", got)
	}
}

func TestReleaseDate_PreOrder(t *testing.T) {
	p := Product{BodyHTML: "Pre-order available now"}
	if got := p.ReleaseDate(); got != "" {
		t.Errorf("ReleaseDate() = %q, want empty", got)
	}
}

func TestAvailable_AllVariantsUnavailable(t *testing.T) {
	p := Product{Variants: []Variant{{Price: "31.99", Available: false}}}
	if p.Available() {
		t.Error("Available() = true, want false")
	}
}

func TestAvailable_FirstVariantAvailable(t *testing.T) {
	p := Product{Variants: []Variant{{Price: "31.99", Available: true}}}
	if !p.Available() {
		t.Error("Available() = false, want true")
	}
}

func TestAvailable_MultipleVariants(t *testing.T) {
	p := Product{Variants: []Variant{
		{Price: "31.99", Available: false},
		{Price: "39.99", Available: true},
	}}
	if !p.Available() {
		t.Error("Available() = false, want true (second variant is available)")
	}
}

func TestTotalInventory(t *testing.T) {
	p := Product{Variants: []Variant{
		{Price: "31.99", InventoryQuantity: 5},
		{Price: "39.99", InventoryQuantity: 3},
	}}
	if got := p.TotalInventory(); got != 8 {
		t.Errorf("TotalInventory() = %d, want 8", got)
	}
}

func TestTotalInventory_Empty(t *testing.T) {
	p := Product{}
	if got := p.TotalInventory(); got != 0 {
		t.Errorf("TotalInventory() = %d, want 0", got)
	}
}

func TestHasDigit(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"abc123", true},
		{"no digits", false},
		{"42", true},
		{"", false},
		{"   ", false},
	}
	for _, tt := range tests {
		if got := hasDigit(tt.input); got != tt.want {
			t.Errorf("hasDigit(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}
