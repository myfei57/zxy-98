package verifycase

import (
	"sync"
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/governor"
	"blasttrt/internal/guide"
	"blasttrt/internal/store"
	trtsync "blasttrt/internal/sync"
)

func TestTrtConcurrentTripArbitration(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	gd := guide.NewService(st, au, nil)
	gv := governor.NewService(st, au)
	sc := trtsync.NewService(st, au)
	gv.Bind(nil, gd, nil)
	sc.Bind(gv, gd)
	_ = gd.SetOpening("u1", 0.4)
	_ = sc.SetBreaker("u1", true)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_ = sc.ManualStop("u1")
	}()
	go func() {
		defer wg.Done()
		_ = sc.GridTrip("u1")
	}()
	wg.Wait()
	if sc.BreakerClosed("u1") {
		t.Fatal("breaker must be open after a stop")
	}
	if !gd.Unloaded("u1") {
		t.Fatal("guide vanes must be fully closed after a stop")
	}
	if gd.Held("u1") {
		t.Fatal("guide vanes must not stay held after a completed stop")
	}
	count, err := au.Count("u1", audit.KindStopComplete)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("both stop paths must converge to one completion, got %d", count)
	}
}
