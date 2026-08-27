package verifycase

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/bypass"
	"blasttrt/internal/governor"
	"blasttrt/internal/guide"
	"blasttrt/internal/store"
)

func TestTrtBypassLatchClear(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	bp := bypass.NewService(st, au)
	gd := guide.NewService(st, au, nil)
	gv := governor.NewService(st, au)
	gv.Bind(nil, gd, bp)
	if err := bp.Latch("u1"); err != nil {
		t.Fatal(err)
	}
	_ = bp.ReportPressure("u1", 0.6)
	if err := bp.RecoverPressure("u1"); err != nil {
		t.Fatal(err)
	}
	if bp.LatchHeld("u1") {
		t.Fatal("bypass latch must clear when the pressure recovers")
	}
	if !gv.Ready("u1") {
		t.Fatal("governor must be ready after the bypass latch clears")
	}
	_ = bp.Close("u1")
	if err := gv.ShedLoad("u1"); err != nil {
		t.Fatalf("second load shed must open the bypass: %v", err)
	}
	if !bp.IsOpen("u1") {
		t.Fatal("bypass must open on the second load shed")
	}
}
