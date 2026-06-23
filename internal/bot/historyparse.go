package bot

import (
	"context"
	"strconv"
	"strings"
)

func (a *App) historyTarget(ctx context.Context, fromID int64, args []string) (targetTGID int64, limit int, ok bool, usage string) {
	limit = 20
	usageSelf := "Usage: /history [1-100]"
	usageAdmin := "Usage: /history <tg_id|name> [1-100]"

	if a.isAdmin(fromID) && len(args) >= 1 {
		if n, err := strconv.Atoi(args[len(args)-1]); err == nil && n >= 1 {
			keyParts := args[:len(args)-1]
			if len(keyParts) == 0 {
				return 0, 0, false, usageAdmin
			}
			u, err := a.store.ResolveUser(ctx, strings.Join(keyParts, " "))
			if err != nil {
				return 0, 0, false, err.Error()
			}
			if n > 100 {
				n = 100
			}
			return u.TGID, n, true, ""
		}
		u, err := a.store.ResolveUser(ctx, strings.Join(args, " "))
		if err != nil {
			return 0, 0, false, err.Error()
		}
		return u.TGID, limit, true, ""
	}

	if len(args) > 0 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 {
			return 0, 0, false, usageSelf
		}
		if n > 100 {
			n = 100
		}
		limit = n
	}
	if _, err := a.store.UserByTGID(ctx, fromID); err != nil {
		return 0, 0, false, "You are not bound. Contact the admin."
	}
	return fromID, limit, true, ""
}