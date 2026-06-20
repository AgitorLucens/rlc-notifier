package main

import (
	"log"
	"os"
	"path/filepath"

	"Notifier/cmd/notify/services"
	"Notifier/cmd/notify/utils"

	"Notifier/repositories"
)

func main() {
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal("cannot get executable path:", err)
	}
	configDir := filepath.Dir(exePath)

	cfg, err := util.LoadConfig(configDir)
	if err != nil {
		cfg, err = util.LoadConfig(".")
		if err != nil {
			log.Fatal("cannot load config:", err)
		}
	}

	if cfg.SMTPTo == "" {
		log.Fatal("SMTP_TO is required (set it in app.env or as an environment variable)")
	}

	dbPath := cfg.DBPath
	if dbPath == "" {
		localAppData := os.Getenv("LOCALAPPDATA")
		if localAppData == "" {
			localAppData = os.Getenv("HOME")
		}
		dbPath = filepath.Join(localAppData, "hw-rlc-notifier", "rlc.db")
	}

	fetcher := repositories.NewShopifyClient()

	store, err := repositories.NewSQLiteStore(dbPath)
	if err != nil {
		log.Fatal("cannot open store:", err)
	}
	defer store.Close()

	sender := repositories.NewSMTPSender(
		repositories.SMTPConfig{
			Host:     cfg.SMTPHost,
			Port:     cfg.SMTPPort,
			From:     cfg.SMTPFrom,
			Username: cfg.SMTPUsername,
			Password: cfg.SMTPPassword,
		},
	)

	svc := services.NewNotifierService(fetcher, store, sender, dbPath, cfg.SMTPTo)
	if err := svc.Run(); err != nil {
		log.Fatal("Error:", err)
	}
}
