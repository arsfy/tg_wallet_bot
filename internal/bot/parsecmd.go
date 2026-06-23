package bot

import (
	"strings"
	"time"
)

func splitAdjustArgs(args []string) (userKey, amount, reason string, at time.Time, ok bool) {
	at = time.Now()
	if len(args) < 3 {
		return "", "", "", at, false
	}

	amountIdx := -1
	for i := 1; i < len(args); i++ {
		if _, err := evalAmountExpr(args[i]); err == nil {
			amountIdx = i
			break
		}
	}
	if amountIdx < 0 {
		return "", "", "", at, false
	}

	userKey = args[0]
	amount = args[amountIdx]
	reasonParts := args[amountIdx+1:]

	if len(reasonParts) > 0 {
		if t, parsed := parseOpTime(reasonParts[len(reasonParts)-1]); parsed {
			at = t
			reasonParts = reasonParts[:len(reasonParts)-1]
		}
	}
	reason = strings.Join(reasonParts, " ")
	return userKey, amount, reason, at, true
}

func splitAddArgs(args []string) (userKey, amount, reason string, at time.Time, ok bool) {
	return splitAdjustArgs(args)
}

func splitDeductArgs(args []string) (userKey, amount, reason string, at time.Time, ok bool) {
	return splitAdjustArgs(args)
}