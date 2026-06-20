package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"Notifier/repositories"
)

type App struct {
	ctx           context.Context
	fetcher       *repositories.ShopifyClient
	bannedIDs     map[int64]bool
	bannedPath    string
}

type ProductInfo struct {
	ID          int64    `json:"id"`
	Title       string   `json:"title"`
	Price       string   `json:"price"`
	ImageURL    string   `json:"image_url"`
	Images      []string `json:"images"`
	ProductURL  string   `json:"product_url"`
	ReleaseDate string   `json:"release_date"`
	BodyHTML    string   `json:"body_html"`
	Available   bool     `json:"available"`
	Banned      bool     `json:"banned"`
}

func NewApp() *App {
	exe, _ := os.Executable()
	dir := filepath.Dir(exe)
	return &App{
		fetcher:    repositories.NewShopifyClient(),
		bannedIDs:  make(map[int64]bool),
		bannedPath: filepath.Join(dir, "banned_products.json"),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.loadBans()
}

func (a *App) loadBans() {
	data, err := os.ReadFile(a.bannedPath)
	if err != nil {
		return
	}
	var ids []int64
	if err := json.Unmarshal(data, &ids); err != nil {
		return
	}
	for _, id := range ids {
		a.bannedIDs[id] = true
	}
}

func (a *App) saveBans() error {
	ids := make([]int64, 0, len(a.bannedIDs))
	for id := range a.bannedIDs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	data, err := json.MarshalIndent(ids, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return os.WriteFile(a.bannedPath, data, 0644)
}

func (a *App) GetProducts() ([]ProductInfo, error) {
	products, err := a.fetcher.FetchProducts()
	if err != nil {
		return nil, fmt.Errorf("fetch products: %w", err)
	}

	info := make([]ProductInfo, 0, len(products))
	for _, p := range products {
		imgs := make([]string, 0, len(p.Images))
		for _, img := range p.Images {
			imgs = append(imgs, img.Src)
		}
		info = append(info, ProductInfo{
			ID:          p.ID,
			Title:       p.Title,
			Price:       p.Price(),
			ImageURL:    p.ImageURL(),
			Images:      imgs,
			ProductURL:  p.URL(),
			ReleaseDate: p.ReleaseDate(),
			BodyHTML:    p.BodyHTML,
			Available:   p.Available(),
			Banned:      a.bannedIDs[p.ID],
		})
	}
	return info, nil
}

func (a *App) ToggleBan(id int64) error {
	if a.bannedIDs[id] {
		delete(a.bannedIDs, id)
	} else {
		a.bannedIDs[id] = true
	}
	return a.saveBans()
}

func (a *App) IsBanned(id int64) bool {
	return a.bannedIDs[id]
}

func (a *App) GetBannedIDs() []int64 {
	ids := make([]int64, 0, len(a.bannedIDs))
	for id := range a.bannedIDs {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func (a *App) SyncBans() error {
	return a.saveBans()
}
