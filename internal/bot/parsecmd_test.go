package bot

import (
	"testing"
	"time"
)

func TestSplitAdjustArgsTimeAtEnd(t *testing.T) {
	args := []string{"Hat", "101.29+20.54+471.13", "Init", "2026-01-01"}
	userKey, amount, reason, at, ok := splitAdjustArgs(args)
	if !ok {
		t.Fatal("expected ok")
	}
	if userKey != "Hat" || amount != "101.29+20.54+471.13" || reason != "Init" {
		t.Fatalf("got %q %q %q", userKey, amount, reason)
	}
	if at.In(time.Local).Format("2006-01-02") != "2026-01-01" {
		t.Fatalf("time %v", at)
	}
}