package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Token          string
	SuperAdminTGID int64
	DBPath         string
}

func Load() (Config, error) {
	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		return Config{}, fmt.Errorf("TELEGRAM_BOT_TOKEN is required")
	}

	adminStr := os.Getenv("SUPER_ADMIN_TG_ID")
	if adminStr == "" {
		return Config{}, fmt.Errorf("SUPER_ADMIN_TG_ID is required")
	}
	adminID, err := strconv.ParseInt(adminStr, 10, 64)
	if err != nil {
		return Config{}, fmt.Errorf("SUPER_ADMIN_TG_ID must be a numeric Telegram user id")
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "wallet.db"
	}

	return Config{
		Token:          token,
		SuperAdminTGID: adminID,
		DBPath:         dbPath,
	}, nil
}