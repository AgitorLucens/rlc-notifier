# Hot Wheels RLC Notifier

Monitors the Mattel Creations RLC collection page for new Hot Wheels Red Line Club drops and sends a styled HTML email notification via Brevo SMTP.

## Project Structure

```
hw-rlc-notifier/
├── Notifier/
│   ├── main.go                    # CLI entry point
│   ├── app.env                    # Config (SMTP, etc.)
│   ├── go.mod / go.sum
│   ├── hw-rlc-notifier.exe        # Built binary
│   ├── internals/
│   │   ├── monitor/monitor.go     # Shopify JSON API client
│   │   ├── store/store.go         # SQLite state management
│   │   ├── notifier/notifier.go   # Orchestration + HTML email builder
│   │   ├── stmp/smtp.go           # SMTP email sender
│   └── utils/
│       └── config.go              # Viper config loader
├── STMP/                          # (unused, kept for reference)
└── Task-RLC-Notifier.xml          # Windows Task Scheduler import
```

## First-time Setup (Brevo)

1. Create a free account at **https://www.brevo.com/** (300 emails/day free, no credit card)
2. Verify your sender email under **Sender Authentication → Add a sender**
3. Go to **Settings → SMTP & API → My SMTP** — note your SMTP login (e.g. `xxx@smtp-brevo.com`)
4. Click **Generate a new SMTP key** and copy it

## Configuration (`Notifier/app.env`)

| Variable | Description |
|---|---|
| `SMTP_TO` | Recipient email (where notifications arrive) |
| `SMTP_HOST` | `smtp-relay.brevo.com` |
| `SMTP_PORT` | `587` |
| `SMTP_FROM` | Verified sender email in Brevo |
| `SMTP_USERNAME` | Brevo SMTP login (from SMTP & API page) |
| `SMTP_PASSWORD` | Brevo SMTP key |
| `RLC_DB_PATH` | SQLite path (default: `%LOCALAPPDATA%\hw-rlc-notifier\rlc.db`) |

## Build

```powershell
cd Notifier
go build -o hw-rlc-notifier.exe .
```

## Test manually

```powershell
cd Notifier
.\hw-rlc-notifier.exe
```

## Windows Task Scheduler

1. Build the binary (see above).
2. Open **Task Scheduler** → **Import Task…** → select `Task-RLC-Notifier.xml`.
3. Adjust the path in the **Actions** tab if your binary is elsewhere.
4. The task runs daily at 09:00 and 21:00.

The app reads `app.env` from the same directory as the `.exe`, so no system environment variables are needed.
