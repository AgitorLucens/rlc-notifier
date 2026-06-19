package notifier

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"Notifier/internals/monitor"
	"Notifier/internals/stmp"
	"Notifier/internals/store"
	"Notifier/utils"
)

func Run(cfg util.Config) error {
	dbPath := cfg.DBPath
	if dbPath == "" {
		dbPath = defaultDBPath()
	}

	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create db dir: %w", err)
	}

	s, err := store.Open(dbPath)
	if err != nil {
		return fmt.Errorf("store open: %w", err)
	}
	defer s.Close()

	products, err := monitor.FetchProducts()
	if err != nil {
		return fmt.Errorf("fetch products: %w", err)
	}

	var pendingProducts []monitor.Product
	for _, p := range products {
		needed, err := s.NeedsNotification(p.ID)
		if err != nil {
			return fmt.Errorf("check needs notification: %w", err)
		}
		if !needed {
			continue
		}

		exists, err := s.Exists(p.ID)
		if err != nil {
			return fmt.Errorf("check exists: %w", err)
		}
		if !exists {
			if err := s.Insert(p.ID, p.Title); err != nil {
				return fmt.Errorf("insert product %d: %w", p.ID, err)
			}
		}

		pendingProducts = append(pendingProducts, p)
	}

	if len(pendingProducts) == 0 {
		println("No new RLC drops detected.")
		return nil
	}

	subject := fmt.Sprintf("New Hot Wheels RLC Drop%s Detected!", plural(len(pendingProducts)))
	body := buildEmailBody(pendingProducts)

	smtpCfg := stmp.Config{
		Host:     cfg.SMTPHost,
		Port:     cfg.SMTPPort,
		From:     cfg.SMTPFrom,
		Username: cfg.SMTPUsername,
		Password: cfg.SMTPPassword,
	}

	if err := stmp.SendEmail(smtpCfg, cfg.SMTPTo, subject, body); err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	var pendingIDs []int64
	for _, p := range pendingProducts {
		pendingIDs = append(pendingIDs, p.ID)
	}
	if err := s.MarkNotified(pendingIDs); err != nil {
		return fmt.Errorf("mark notified: %w", err)
	}

	fmt.Printf("Notified about %d new RLC drop(s).\n", len(pendingProducts))
	return nil
}

func buildEmailBody(products []monitor.Product) string {
	var b strings.Builder
	b.WriteString(`<!DOCTYPE html>
<html>
<head>
  <style>
    body { font-family: Arial, sans-serif; background: #50B5E9; margin: 0; padding: 20px; }
    .container { max-width: 600px; margin: 0 auto; }
    .header { background: linear-gradient(135deg, #e53935, #1e1e1e); color: white; padding: 24px; border-radius: 12px 12px 0 0; text-align: center; }
    .header h1 { margin: 0; font-size: 22px; }
    .header p { margin: 6px 0 0; opacity: .85; font-size: 14px; }
    .card { background: white; border-radius: 10px; margin: 16px 0; overflow: hidden; box-shadow: 0 2px 8px rgba(0,0,0,.08); }
    .card img { width: 100%; height: auto; display: block; }
    .card-body { padding: 16px; }
    .card-body h2 { margin: 0 0 6px; font-size: 18px; color: #1e1e1e; }
    .card-body .price { font-size: 20px; font-weight: bold; color: #e53935; margin: 4px 0; }
    .card-body .link { display: inline-block; margin-top: 10px; padding: 10px 20px; background: #e53935; color: white; text-decoration: none; border-radius: 6px; font-size: 14px; }
    .footer { text-align: center; padding: 20px; color: #888; font-size: 13px; }
    .footer a { color: #e53935; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h1>&#128663; New RLC Drop`)
	if len(products) > 1 {
		b.WriteString("s")
	}
	b.WriteString(` Detected!</h1>
      <p>Hot Wheels Red Line Club</p>
    </div>
`)
	for _, p := range products {
		b.WriteString(`    <div class="card">
`)
		if img := p.ImageURL(); img != "" {
			b.WriteString(fmt.Sprintf(`      <img src="%s" alt="%s">`, img, htmlEsc(p.Title)))
			b.WriteString("\n")
		}
		b.WriteString(`      <div class="card-body">
        <h2>`)
		b.WriteString(htmlEsc(p.Title))
		b.WriteString(`</h2>
`)
		if price := p.Price(); price != "" {
			b.WriteString(fmt.Sprintf(`        <div class="price">$%s</div>`, price))
			b.WriteString("\n")
		}
		b.WriteString(fmt.Sprintf(`        <a class="link" href="%s" target="_blank">View on Mattel Creations</a>
      </div>
    </div>
`, htmlEsc(p.URL())))
	}
	b.WriteString(`    <div class="footer">
      <a href="https://creations.mattel.com/collections/hot-wheels-red-line-club" target="_blank">Browse all RLC cars &rarr;</a>
    </div>
  </div>
</body>
</html>`)
	return b.String()
}

func htmlEsc(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

func plural(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}

func defaultDBPath() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData = os.Getenv("HOME")
	}
	return filepath.Join(localAppData, "hw-rlc-notifier", "rlc.db")
}
