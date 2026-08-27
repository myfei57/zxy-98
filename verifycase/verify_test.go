package verifycase

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/governor"
	"blasttrt/internal/guide"
	"blasttrt/internal/store"
	"blasttrt/internal/sync"
)

func TestTrtTripUnloadOrder(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	gd := guide.NewService(st, au, nil)
	gv := governor.NewService(st, au)
	sc := sync.NewService(st, au)
	gv.Bind(nil, gd, nil)
	sc.Bind(gv, gd)
	_ = gd.SetOpening("u1", 0.55)
	if err := sc.CloseBreaker("u1", 100.0); err != nil {
		t.Fatal(err)
	}
	if err := sc.Trip("u1"); err != nil {
		t.Fatal(err)
	}
	if sc.BreakerClosed("u1") {
		t.Fatal("breaker must open on trip")
	}
	if !gd.Unloaded("u1") {
		t.Fatal("guide vanes must unload immediately after the trip")
	}
}
