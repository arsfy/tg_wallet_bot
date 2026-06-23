package main

import (
	"context"
	"log"
	"os"
	"os/signal"

	tgbot "github.com/go-telegram/bot"
	"github.com/joho/godotenv"

	appbot "tg_wallet_bot/internal/bot"
	"tg_wallet_bot/internal/config"
	"tg_wallet_bot/internal/store"
)

func main() {
	_ = godotenv.Load(".env")

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	st, err := store.Open(cfg.DBPath)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	application := appbot.New(cfg, st)
	b, err := tgbot.New(cfg.Token, application.Options()...)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("bot started")
	b.Start(ctx)
}
