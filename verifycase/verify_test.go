package verifycase

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/seal"
	"blasttrt/internal/store"
	"blasttrt/internal/turbine"
)

func TestTrtSealBeforeTurning(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	se := seal.NewService(st, au)
	tb := turbine.NewService(st, au)
	tb.BindSeal(se)
	if err := tb.StartTurning("u1"); err == nil {
		t.Fatal("turning must not start before the seal gas is supplied")
	}
	if tb.Turning("u1") {
		t.Fatal("turning gear must stay off without seal gas")
	}
	if err := se.SupplyGas("u1"); err != nil {
		t.Fatal(err)
	}
	if err := tb.StartTurning("u1"); err != nil {
		t.Fatal(err)
	}
	st2, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au2 := audit.NewService(st2)
	se2 := seal.NewService(st2, au2)
	tb2 := turbine.NewService(st2, au2)
	tb2.BindSeal(se2)
	if err := tb2.StartTurning("u1"); err == nil {
		t.Fatal("restart must not allow turning before the seal gas is re-established")
	}
}
