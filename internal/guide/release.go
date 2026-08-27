package guide

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) Release(unit domain.UnitID) error {
	if s.dust != nil && s.dust.LatchHeld(unit.String()) {
		return domain.ErrDustLatchHeld
	}
	s.mu.Lock()
	s.locked[unit] = false
	s.mu.Unlock()
	record := domain.LatchRecord{Unit: unit.String(), Held: false, At: domain.NowString()}
	if err := s.store.Write(store.GuideLockKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindGuideRelease, "guide vanes released")
}

func (s *Service) Locked(unit domain.UnitID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.locked[unit]
}

func (s *Service) ReleaseStatus(unit domain.UnitID) string {
	if s.Locked(unit) {
		return "locked"
	}
	return "released"
}
