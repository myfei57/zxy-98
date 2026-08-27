package guide

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) Hold(unit domain.UnitID) error {
	s.mu.Lock()
	s.locked[unit] = true
	s.mu.Unlock()
	record := domain.LatchRecord{Unit: unit.String(), Held: true, At: domain.NowString()}
	if err := s.store.Write(store.GuideLockKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindGuideLock, "guide vanes locked")
}

func (s *Service) Held(unit domain.UnitID) bool {
	return s.Locked(unit)
}

func (s *Service) HoldReason(unit domain.UnitID) string {
	if s.Locked(unit) {
		return "locked by interlock"
	}
	return "none"
}
