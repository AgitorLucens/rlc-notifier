package models

import (
	"fmt"
	"regexp"
	"strings"
)

type Product struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Handle      string    `json:"handle"`
	BodyHTML    string    `json:"body_html"`
	PublishedAt string    `json:"published_at"`
	CreatedAt   string    `json:"created_at"`
	Variants    []Variant `json:"variants"`
	Images      []Image   `json:"images"`
}

type Variant struct {
	Price             string `json:"price"`
	Available         bool   `json:"available"`
	InventoryQuantity int    `json:"inventory_quantity"`
}

type Image struct {
	Src string `json:"src"`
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

func (p Product) Available() bool {
	for _, v := range p.Variants {
		if v.Available {
			return true
		}
	}
	return false
}

func (p Product) TotalInventory() int {
	var total int
	for _, v := range p.Variants {
		total += v.InventoryQuantity
	}
	return total
}

func (p Product) URL() string {
	return fmt.Sprintf("https://creations.mattel.com/products/%s", p.Handle)
}

var releaseDateRe = regexp.MustCompile(`(?i)(?:Release Date|Launch(?:es)? Date?)\s*:?\s*([^<]+)`)

func (p Product) ReleaseDate() string {
	matches := releaseDateRe.FindStringSubmatch(p.BodyHTML)
	if len(matches) >= 2 {
		date := strings.TrimSpace(matches[1])
		date = strings.TrimRight(date, ".")
		if hasDigit(date) {
			return date
		}
	}

	if strings.Contains(p.BodyHTML, "Coming Soon") || strings.Contains(p.BodyHTML, "Pre-order") || strings.Contains(p.BodyHTML, "Launches") {
		launchRe := regexp.MustCompile(`(?i)Launches\s+([^<.,]+(?:20\d{2})?)`)
		if m := launchRe.FindStringSubmatch(p.BodyHTML); len(m) >= 2 {
			return "Launches " + strings.TrimSpace(m[1])
		}
	}

	return ""
}

func hasDigit(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			return true
		}
	}
	return false
}
