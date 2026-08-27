package verifycase

import (
	"sync"
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/governor"
	"blasttrt/internal/guide"
	"blasttrt/internal/store"
	"blasttrt/internal/turbine"
)

func TestTrtConcurrentGuideAdjust(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	gd := guide.NewService(st, au, nil)
	tb := turbine.NewService(st, au)
	gv := governor.NewService(st, au)
	gv.Bind(tb, gd, nil)
	_ = tb.ReportSpeed("u1", 3000)
	const writers = 8
	const perWriter = 50
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			<-start
			for j := 0; j < perWriter; j++ {
				if n%2 == 0 {
					_ = gd.DispatchSetpoint("u1", float64(n*1000+j))
				} else {
					_ = gv.AutoAdjust("u1")
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	want := writers * perWriter
	if got := gd.SetpointVersion("u1"); got != want {
		t.Fatalf("every acknowledged command must be counted, got %d want %d", got, want)
	}
	if last := gd.LastSetpoint("u1"); last.Version != want {
		t.Fatalf("last acknowledged setpoint must carry the final version, got %d want %d", last.Version, want)
	}
}
