package bot

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tgbot "github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"

	"tg_wallet_bot/internal/config"
	"tg_wallet_bot/internal/store"
)

type App struct {
	cfg   config.Config
	store *store.Store
}

func New(cfg config.Config, st *store.Store) *App {
	return &App{cfg: cfg, store: st}
}

func (a *App) Options() []tgbot.Option {
	return []tgbot.Option{
		tgbot.WithDefaultHandler(a.onMessage),
	}
}

func (a *App) onMessage(ctx context.Context, b *tgbot.Bot, update *models.Update) {
	if update.Message == nil || update.Message.Text == "" {
		return
	}
	text := strings.TrimSpace(update.Message.Text)
	if !strings.HasPrefix(text, "/") {
		return
	}

	msg := update.Message
	fromID := msg.From.ID
	chatID := msg.Chat.ID
	parts := strings.Fields(text)
	cmd := parts[0]
	if i := strings.Index(cmd, "@"); i >= 0 {
		cmd = cmd[:i]
	}
	args := parts[1:]

	switch cmd {
	case "/start":
		a.cmdStart(ctx, b, chatID, fromID)
	case "/me":
		a.cmdMe(ctx, b, chatID, fromID, args)
	case "/history":
		a.cmdHistory(ctx, b, chatID, fromID, args)
	case "/bind":
		a.cmdBind(ctx, b, chatID, fromID, args)
	case "/add":
		a.cmdAdd(ctx, b, chatID, fromID, args)
	case "/deduct":
		a.cmdDeduct(ctx, b, chatID, fromID, args)
	case "/users":
		a.cmdUsers(ctx, b, chatID, fromID)
	case "/backup":
		a.cmdBackup(ctx, b, chatID, fromID)
	default:
		a.reply(ctx, b, chatID, msg.ID, "Unknown command. Send /start for help.")
	}
}

func (a *App) isAdmin(tgID int64) bool {
	return tgID == a.cfg.SuperAdminTGID
}

func (a *App) cmdStart(ctx context.Context, b *tgbot.Bot, chatID, fromID int64) {
	var msg string
	if a.isAdmin(fromID) {
		msg = "Super admin commands:\n" +
			"/bind <tg_id> [name] — bind user\n" +
			"/add <tg_id|name> <amount> <reason> [time] — credit; amount supports + - * / ( ); optional time at end\n" +
			"/deduct <tg_id|name> <amount> <reason> [time] — debit; same rules; times use system timezone\n" +
			"/users — list users\n" +
			"/backup — send database backup to this chat\n\n" +
			"User commands:\n/me — profile and balance\n/me <tg_id|name> — lookup user (admin)\n/history [limit] — transaction history\n/history <tg_id|name> [limit] — lookup user (admin)"
	} else {
		msg = "User commands:\n/me — profile and balance\n/history [limit] — transaction history"
	}
	a.reply(ctx, b, chatID, 0, msg)
}

func (a *App) cmdMe(ctx context.Context, b *tgbot.Bot, chatID, fromID int64, args []string) {
	var u *store.User
	var err error
	if a.isAdmin(fromID) && len(args) >= 1 {
		u, err = a.store.ResolveUser(ctx, strings.Join(args, " "))
		if err != nil {
			a.reply(ctx, b, chatID, 0, err.Error())
			return
		}
	} else {
		if !a.isAdmin(fromID) && len(args) > 0 {
			a.reply(ctx, b, chatID, 0, "Usage: /me")
			return
		}
		u, err = a.store.UserByTGID(ctx, fromID)
		if err != nil {
			a.reply(ctx, b, chatID, 0, "You are not bound. Contact the admin.")
			return
		}
	}
	name := u.DisplayName
	if name == "" {
		name = "-"
	}
	text := fmt.Sprintf("TG ID: %d\nName: %s\nBalance: %s", u.TGID, name, formatMoney(u.Balance))
	a.reply(ctx, b, chatID, 0, text)
}

func (a *App) cmdHistory(ctx context.Context, b *tgbot.Bot, chatID, fromID int64, args []string) {
	targetTGID, limit, ok, usage := a.historyTarget(ctx, fromID, args)
	if !ok {
		a.reply(ctx, b, chatID, 0, usage)
		return
	}

	txs, err := a.store.UserTransactions(ctx, targetTGID, limit)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Query failed.")
		return
	}

	u, err := a.store.UserByTGID(ctx, targetTGID)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Query failed.")
		return
	}

	title, subtitle, _ := historyCaption(u, limit)
	png, err := renderHistoryPNG(txs, title, subtitle)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Failed to render history.")
		return
	}

	_, err = b.SendPhoto(ctx, &tgbot.SendPhotoParams{
		ChatID: chatID,
		Photo: &models.InputFileUpload{
			Filename: "history.png",
			Data:     bytes.NewReader(png),
		},
	})
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Send failed: "+err.Error())
	}
}

func (a *App) cmdBind(ctx context.Context, b *tgbot.Bot, chatID, fromID int64, args []string) {
	if !a.isAdmin(fromID) {
		a.reply(ctx, b, chatID, 0, "Permission denied.")
		return
	}
	if len(args) < 1 {
		a.reply(ctx, b, chatID, 0, "Usage: /bind <tg_id> [name]")
		return
	}
	tgID, err := strconv.ParseInt(args[0], 10, 64)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Invalid tg_id.")
		return
	}
	name := ""
	if len(args) > 1 {
		name = strings.Join(args[1:], " ")
	}
	u, err := a.store.BindUser(ctx, tgID, name)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Bind failed: "+err.Error())
		return
	}
	a.reply(ctx, b, chatID, 0, fmt.Sprintf("Bound user %d, balance %s", u.TGID, formatMoney(u.Balance)))
}

func (a *App) cmdAdd(ctx context.Context, b *tgbot.Bot, chatID, fromID int64, args []string) {
	if !a.isAdmin(fromID) {
		a.reply(ctx, b, chatID, 0, "Permission denied.")
		return
	}
	userKey, amount, reason, at, ok := splitAddArgs(args)
	if !ok {
		a.reply(ctx, b, chatID, 0, "Usage: /add <tg_id|name> <amount> <reason> [time]")
		return
	}
	a.adjust(ctx, b, chatID, fromID, userKey, amount, reason, true, at)
}

func (a *App) cmdDeduct(ctx context.Context, b *tgbot.Bot, chatID, fromID int64, args []string) {
	if !a.isAdmin(fromID) {
		a.reply(ctx, b, chatID, 0, "Permission denied.")
		return
	}
	userKey, amount, reason, at, ok := splitDeductArgs(args)
	if !ok {
		a.reply(ctx, b, chatID, 0, "Usage: /deduct <tg_id|name> <amount> <reason> [time]")
		return
	}
	a.adjust(ctx, b, chatID, fromID, userKey, amount, reason, false, at)
}

func (a *App) adjust(ctx context.Context, b *tgbot.Bot, chatID, adminID int64, userKey, amountStr, reason string, credit bool, at time.Time) {
	u, err := a.store.ResolveUser(ctx, userKey)
	if err != nil {
		a.reply(ctx, b, chatID, 0, err.Error())
		return
	}
	cents, err := parseAmount(amountStr)
	if err != nil {
		a.reply(ctx, b, chatID, 0, err.Error())
		return
	}
	if cents < 0 {
		cents = -cents
	}
	if !credit {
		cents = -cents
	}

	u, _, err = a.store.AdjustBalance(ctx, u.TGID, adminID, cents, reason, at)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Operation failed: "+err.Error())
		return
	}
	label := u.DisplayName
	if label == "" {
		label = fmt.Sprintf("%d", u.TGID)
	}
	a.reply(ctx, b, chatID, 0, fmt.Sprintf("%s (%d) balance is now %s", label, u.TGID, formatMoney(u.Balance)))
}

func (a *App) cmdBackup(ctx context.Context, b *tgbot.Bot, chatID, fromID int64) {
	if !a.isAdmin(fromID) {
		a.reply(ctx, b, chatID, 0, "Permission denied.")
		return
	}
	data, err := os.ReadFile(a.cfg.DBPath)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Failed to read database: "+err.Error())
		return
	}
	name := filepath.Base(a.cfg.DBPath)
	_, err = b.SendDocument(ctx, &tgbot.SendDocumentParams{
		ChatID: chatID,
		Document: &models.InputFileUpload{
			Filename: name,
			Data:     bytes.NewReader(data),
		},
		Caption: "wallet db backup",
	})
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Send failed: "+err.Error())
		return
	}
}

func (a *App) cmdUsers(ctx context.Context, b *tgbot.Bot, chatID, fromID int64) {
	if !a.isAdmin(fromID) {
		a.reply(ctx, b, chatID, 0, "Permission denied.")
		return
	}
	users, err := a.store.ListUsers(ctx)
	if err != nil {
		a.reply(ctx, b, chatID, 0, "Query failed.")
		return
	}
	if len(users) == 0 {
		a.reply(ctx, b, chatID, 0, "No users yet.")
		return
	}
	var lines []string
	for _, u := range users {
		name := u.DisplayName
		if name == "" {
			name = "-"
		}
		lines = append(lines, fmt.Sprintf("%d | %s | %s", u.TGID, name, formatMoney(u.Balance)))
	}
	text := "Users:\n```\n" + strings.Join(lines, "\n") + "\n```"
	a.replyMarkdown(ctx, b, chatID, 0, text)
}

func (a *App) reply(ctx context.Context, b *tgbot.Bot, chatID int64, replyTo int, text string) {
	params := &tgbot.SendMessageParams{
		ChatID: chatID,
		Text:   text,
	}
	if replyTo != 0 {
		params.ReplyParameters = &models.ReplyParameters{MessageID: replyTo}
	}
	_, _ = b.SendMessage(ctx, params)
}

func (a *App) replyMarkdown(ctx context.Context, b *tgbot.Bot, chatID int64, replyTo int, text string) {
	params := &tgbot.SendMessageParams{
		ChatID:    chatID,
		Text:      text,
		ParseMode: models.ParseModeMarkdown,
	}
	if replyTo != 0 {
		params.ReplyParameters = &models.ReplyParameters{MessageID: replyTo}
	}
	_, err := b.SendMessage(ctx, params)
	if err != nil {
		plain := strings.ReplaceAll(text, "```", "")
		a.reply(ctx, b, chatID, replyTo, plain)
	}
}