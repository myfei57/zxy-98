package guide

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/dust"
	"blasttrt/internal/lube"
	"blasttrt/internal/store"
)

type Service struct {
	store           *store.Store
	audit           *audit.Service
	lube            *lube.Service
	dust            *dust.Service
	mu              sync.Mutex
	opening         map[domain.UnitID]float64
	open            map[domain.UnitID]bool
	locked          map[domain.UnitID]bool
	setpoint        map[domain.UnitID]float64
	setpointVersion map[domain.UnitID]int
	setpointSource  map[domain.UnitID]string
}

func NewService(st *store.Store, au *audit.Service, lu *lube.Service) *Service {
	return &Service{
		store:           st,
		audit:           au,
		lube:            lu,
		opening:         map[domain.UnitID]float64{},
		open:            map[domain.UnitID]bool{},
		locked:          map[domain.UnitID]bool{},
		setpoint:        map[domain.UnitID]float64{},
		setpointVersion: map[domain.UnitID]int{},
		setpointSource:  map[domain.UnitID]string{},
	}
}

func (s *Service) BindDust(dv *dust.Service) {
	s.dust = dv
}

func (s *Service) Open(unit domain.UnitID) error {
	if s.lube == nil {
		return domain.ErrLubeNotReady
	}
	// 导叶开启联锁：润滑油压必须既建立（live）又落盘（durable）。
	// 只看内存的 PressureOK 会被启动流程塞入的瞬时假值骗过，导致
	// 油压尚未真正建立就放开导叶、透平干转烧瓦。落盘记录才是油泵
	// 已经把压力顶起来的可靠证据。
	if !s.lube.PressureOK(unit.String()) {
		return domain.ErrLubeNotReady
	}
	if !s.lube.Durable(unit.String()) {
		return domain.ErrLubeNotDurable
	}
	if s.locked[unit] {
		return domain.ErrVaneLocked
	}
	s.mu.Lock()
	s.open[unit] = true
	s.opening[unit] = 0.25
	s.mu.Unlock()
	record := domain.SetpointRecord{
		Unit:    unit.String(),
		Value:   s.Opening(unit),
		Source:  "start-sequence",
		Version: s.setpointVersion[unit] + 1,
		At:      domain.NowString(),
	}
	if err := s.store.Write(store.GuideKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindGuideOpen, "guide vanes opened")
}

func (s *Service) IsOpen(unit domain.UnitID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open[unit]
}

func (s *Service) Opening(unit domain.UnitID) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opening[unit]
}

func (s *Service) Close(unit domain.UnitID) error {
	s.mu.Lock()
	s.open[unit] = false
	s.opening[unit] = 0
	s.mu.Unlock()
	record := domain.SetpointRecord{
		Unit:    unit.String(),
		Value:   0,
		Source:  "manual",
		Version: s.setpointVersion[unit] + 1,
		At:      domain.NowString(),
	}
	if err := s.store.Write(store.GuideKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindGuideClose, "guide vanes closed")
}

func (s *Service) SetOpening(unit domain.UnitID, value float64) error {
	s.mu.Lock()
	s.opening[unit] = value
	s.open[unit] = value > 0.01
	s.mu.Unlock()
	record := domain.SetpointRecord{
		Unit:    unit.String(),
		Value:   value,
		Source:  "restore",
		Version: s.setpointVersion[unit] + 1,
		At:      domain.NowString(),
	}
	return s.store.Write(store.GuideKey(unit.String()), record)
}

func (s *Service) Restore(unit domain.UnitID) error {
	var record domain.SetpointRecord
	if err := s.store.Read(store.GuideKey(unit.String()), &record); err != nil {
		return err
	}
	s.mu.Lock()
	s.opening[unit] = record.Value
	s.open[unit] = record.Value > 0.01
	s.mu.Unlock()
	if s.lube == nil {
		return nil
	}
	_, err := s.lube.Restored(unit.String())
	return err
}

func (s *Service) RestoredPressure(unit domain.UnitID) float64 {
	if s.lube == nil {
		return 0
	}
	value, err := s.lube.Restored(unit.String())
	if err != nil {
		return 0
	}
	return value
}

func (s *Service) String() string {
	return fmt.Sprintf("guide(%s)", s.store.Root())
}
