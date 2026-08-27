package main

import (
	"flag"
	"log"
	"net/http"

	"blasttrt/internal/audit"
	"blasttrt/internal/bypass"
	"blasttrt/internal/console"
	"blasttrt/internal/dust"
	"blasttrt/internal/governor"
	"blasttrt/internal/grid"
	"blasttrt/internal/guide"
	"blasttrt/internal/lube"
	"blasttrt/internal/ns"
	"blasttrt/internal/seal"
	"blasttrt/internal/store"
	"blasttrt/internal/sync"
	"blasttrt/internal/turbine"
)

func main() {
	addr := flag.String("addr", ":8098", "http listen address")
	dataDir := flag.String("data", "./data", "data directory")
	flag.Parse()

	st, err := store.New(*dataDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	plant, err := ns.NewPlant(st)
	if err != nil {
		log.Fatalf("init plant: %v", err)
	}
	for _, unit := range ns.DefaultUnits() {
		if err := plant.Register(unit); err != nil {
			log.Fatalf("register unit: %v", err)
		}
	}
	au := audit.NewService(st)
	lu := lube.NewService(st, au)
	se := seal.NewService(st, au)
	tb := turbine.NewService(st, au)
	tb.BindSeal(se)
	du := dust.NewService(st, au)
	bp := bypass.NewService(st, au)
	gd := guide.NewService(st, au, lu)
	gd.BindDust(du)
	gv := governor.NewService(st, au)
	gv.Bind(tb, gd, bp)
	sc := sync.NewService(st, au)
	sc.Bind(gv, gd)
	gr := grid.NewService(st, au)

	for _, unit := range plant.List() {
		// lube 油压先恢复，确保 guide.Restore 内部读取落盘记录时数据已就位，
		// 也让重启后内存 PressureOK 与盘上 Durable 保持一致。
		_ = lu.Restore(unit.ID.String())
		_ = gd.Restore(unit.ID)
		_ = sc.Restore(unit.ID.String())
		_ = se.Restore(unit.ID.String())
		_, _ = gv.RestoreCurve(unit.ID.String())
	}

	server := console.NewServer(st, plant, au, tb, gd, lu, se, gv, sc, gr, bp, du)
	log.Printf("blasttrt console listening on %s (data %s)", *addr, *dataDir)
	if err := http.ListenAndServe(*addr, server.Router()); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
