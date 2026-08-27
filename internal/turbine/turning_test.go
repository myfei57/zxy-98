package turbine

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/seal"
	"blasttrt/internal/store"
)

func newTurningFixture(t *testing.T) (*Service, *seal.Service) {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	au := audit.NewService(st)
	se := seal.NewService(st, au)
	tb := NewService(st, au)
	tb.BindSeal(se)
	return tb, se
}

// 不供轴封气就投盘车，必须被联锁拒绝，且盘车不得进入转动状态。
func TestStartTurningRejectedWithoutSealGas(t *testing.T) {
	tb, _ := newTurningFixture(t)
	const unit domain.UnitID = "U1"

	err := tb.StartTurning(unit)
	if err != domain.ErrSealNotReady {
		t.Fatalf("err = %v, want %v", err, domain.ErrSealNotReady)
	}
	if tb.Turning(unit) {
		t.Fatalf("turning engaged without seal gas; gas would leak into bearing housing")
	}
}

// 供上轴封气后，盘车方可投入。
func TestStartTurningAllowedAfterSealGas(t *testing.T) {
	tb, se := newTurningFixture(t)
	const unit domain.UnitID = "U1"

	if err := se.SupplyGas(unit.String()); err != nil {
		t.Fatalf("supply gas: %v", err)
	}
	if err := tb.StartTurning(unit); err != nil {
		t.Fatalf("start turning after seal gas: %v", err)
	}
	if !tb.Turning(unit) {
		t.Fatalf("turning not engaged after seal gas supplied")
	}
}
