package main

import (
	"log"
	"os"
	"path/filepath"

	"Notifier/internals/notifier"
	"Notifier/utils"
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

	if err := notifier.Run(cfg); err != nil {
		log.Fatal("Error:", err)
	}
}
