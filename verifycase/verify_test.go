package verifycase

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/governor"
	"blasttrt/internal/store"
	"blasttrt/internal/sync"
)

func TestTrtSyncInsideSpeedWindow(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	gv := governor.NewService(st, au)
	sc := sync.NewService(st, au)
	sc.Bind(gv, nil)
	if err := sc.CloseBreaker("u1", 97.5); err == nil {
		t.Fatal("breaker must not close while the speed is outside the window")
	}
	if sc.BreakerClosed("u1") {
		t.Fatal("breaker must stay open outside the sync window")
	}
	if err := sc.CloseBreaker("u1", 100.2); err != nil {
		t.Fatal(err)
	}
}
