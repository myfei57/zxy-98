package verifycase

import (
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/governor"
	"blasttrt/internal/store"
	"blasttrt/internal/sync"
)

func TestTrtGovernorBaselineFresh(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	gv := governor.NewService(st, au)
	sc := sync.NewService(st, au)
	sc.Bind(gv, nil)
	first := domain.SpeedCurve{Unit: "u1", Lower: 99.0, Upper: 101.0, Gain: 1.0, At: domain.NowString()}
	if err := gv.Recalibrate("u1", first); err != nil {
		t.Fatal(err)
	}
	firstWindow := sc.SyncWindow("u1")
	if firstWindow.Lower != 99.0 || firstWindow.Upper != 101.0 {
		t.Fatalf("initial window must match the calibration, got [%v, %v]", firstWindow.Lower, firstWindow.Upper)
	}
	fresh := domain.SpeedCurve{Unit: "u1", Lower: 99.8, Upper: 100.2, Gain: 0.6, At: domain.NowString()}
	if err := gv.Recalibrate("u1", fresh); err != nil {
		t.Fatal(err)
	}
	freshWindow := sc.SyncWindow("u1")
	if freshWindow.Lower != 99.8 || freshWindow.Upper != 100.2 {
		t.Fatalf("sync window must follow the fresh calibration, got [%v, %v]", freshWindow.Lower, freshWindow.Upper)
	}
}
