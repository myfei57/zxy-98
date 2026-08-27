package verifycase

import (
	"os"
	"testing"

	"blasttrt/internal/audit"
	"blasttrt/internal/guide"
	"blasttrt/internal/lube"
	"blasttrt/internal/store"
)

func TestTrtGuideAfterLubeDurable(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au := audit.NewService(st)
	lu := lube.NewService(st, au)
	gd := guide.NewService(st, au, lu)
	block := st.Path(store.LubeKey("u1"))
	if err := os.MkdirAll(block, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = lu.ReportPressure("u1", 0.35)
	if err := gd.Open("u1"); err == nil {
		t.Fatal("guide must not open when the lube pressure is not durable")
	}
	if gd.IsOpen("u1") {
		t.Fatal("guide vanes must stay closed when the lube pressure is not durable")
	}
	if err := os.RemoveAll(block); err != nil {
		t.Fatal(err)
	}
	if err := lu.ReportPressure("u1", 0.35); err != nil {
		t.Fatal(err)
	}
	if err := gd.Open("u1"); err != nil {
		t.Fatal(err)
	}
	st2, err := store.New(dir)
	if err != nil {
		t.Fatal(err)
	}
	au2 := audit.NewService(st2)
	lu2 := lube.NewService(st2, au2)
	gd2 := guide.NewService(st2, au2, lu2)
	if err := gd2.Restore("u1"); err != nil {
		t.Fatalf("restart restore must succeed: %v", err)
	}
	if value := gd2.RestoredPressure("u1"); value != 0.35 {
		t.Fatalf("restart must restore the persisted lube pressure, got %v", value)
	}
}
