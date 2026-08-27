package sync

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/guide"
	"blasttrt/internal/lube"
	"blasttrt/internal/store"
)

// newTripFixture wires a sync.Service bound to a guide.Service so the trip
// path can unload guide vanes. Lube pressure is established first so that
// guide.Open succeeds and leaves the vanes at a non-zero opening.
func newTripFixture(t *testing.T, unit string) (*Service, *guide.Service) {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	au := audit.NewService(st)
	lu := lube.NewService(st, au)
	gd := guide.NewService(st, au, lu)
	sc := NewService(st, au)
	sc.Bind(nil, gd)

	if err := lu.ReportPressure(unit, 0.32); err != nil {
		t.Fatalf("report lube pressure: %v", err)
	}
	if err := gd.Open(domain.UnitID(unit)); err != nil {
		t.Fatalf("open guide vanes: %v", err)
	}
	if got := gd.Opening(domain.UnitID(unit)); got <= 0 {
		t.Fatalf("guide vanes not open before trip: opening=%v", got)
	}
	return sc, gd
}

// TestTripUnloadsGuideVanes is the regression test for the overspeed incident:
// generator protection trip must drop the breaker AND immediately unload the
// guide vanes so the turbine does not run away toward the overspeed trip edge.
func TestTripUnloadsGuideVanes(t *testing.T) {
	const unit = "u1"
	sc, gd := newTripFixture(t, unit)

	if err := sc.Trip(unit); err != nil {
		t.Fatalf("Trip: %v", err)
	}

	if sc.BreakerClosed(unit) {
		t.Fatalf("breaker still closed after trip")
	}
	if !gd.Unloaded(domain.UnitID(unit)) {
		t.Fatalf("guide vanes not unloaded after trip: opening=%v", gd.Opening(domain.UnitID(unit)))
	}
	if got := gd.Opening(domain.UnitID(unit)); got > 0.0001 {
		t.Fatalf("guide opening not zero after trip: %v", got)
	}
}

// TestTripTextIsNonEmpty guards the helper's contract; the console renders it.
func TestTripTextIsNonEmpty(t *testing.T) {
	const unit = "u1"
	sc, _ := newTripFixture(t, unit)
	if sc.TripText(unit) == "" {
		t.Fatalf("TripText returned empty string")
	}
}
