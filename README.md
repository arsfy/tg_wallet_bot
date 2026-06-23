# tg_wallet_bot

Multi-user ledger Telegram Bot

## Environment

| Variable | Description |
|----------|-------------|
| `TELEGRAM_BOT_TOKEN` | BotFather token |
| `SUPER_ADMIN_TG_ID` | Super admin Telegram user ID |
| `DB_PATH` | Database path, default `wallet.db` |

## Commands

**Super admin** (`SUPER_ADMIN_TG_ID`)

- `/bind <tg_id> [name]` — bind user
- `/add <tg_id|name> <amount> <reason> [time]` — credit; user by tg id or name; amount expression; optional time at end (system timezone)
- `/deduct <tg_id|name> <amount> <reason> [time]` — debit; same rules; time: `2024-12-12`, `2024-12-12 15:04:05`, or RFC3339
- `/users` — list users
- `/backup` — send the local database file to the current chat (private or group)

**Bound users**

- `/me` — profile and balance
- `/history [limit]` — transaction table as PNG (green credit, red debit; default 20, max 100)

**Super admin** can also query any bound user:

- `/me <tg_id|name>`
- `/history <tg_id|name> [limit]`

## Run

```bash
cp .env.example .env
go run ./cmd/bot
```

Loads `.env` from the current working directory on startup (does not override existing env vars).

Works in private chats and groups; replies are posted in the same chat where the command was sent.

```bash
go build -o bin/tg_wallet_bot ./cmd/bot
```