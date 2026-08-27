package guide

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) Unload(unit domain.UnitID) error {
	s.mu.Lock()
	s.opening[unit] = 0
	s.open[unit] = false
	s.mu.Unlock()
	record := domain.SetpointRecord{
		Unit:    unit.String(),
		Value:   0,
		Source:  "unload",
		Version: s.setpointVersion[unit] + 1,
		At:      domain.NowString(),
	}
	if err := s.store.Write(store.GuideKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindGuideUnload, "guide vanes unloaded")
}

func (s *Service) Unloaded(unit domain.UnitID) bool {
	return s.Opening(unit) <= 0.0001
}

func (s *Service) UnloadPercent(unit domain.UnitID) float64 {
	return s.Opening(unit)
}
