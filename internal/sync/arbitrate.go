package sync

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) ManualStop(unit string) error {
	return s.arbitrate(unit, "manual")
}

func (s *Service) GridTrip(unit string) error {
	return s.arbitrate(unit, "grid")
}

func (s *Service) arbitrate(unit string, source string) error {
	s.mu.Lock()
	if s.stopDone[unit] {
		s.mu.Unlock()
		return domain.ErrAlreadyStopped
	}
	s.stopDone[unit] = true
	s.breaker[unit] = false
	s.mu.Unlock()
	record := domain.BreakerRecord{Unit: unit, Closed: false, At: domain.NowString()}
	if err := s.store.Write(store.SyncKey(unit), record); err != nil {
		return err
	}
	if err := s.audit.Record(domain.UnitID(unit), audit.KindBreakerOpen, "breaker opened by "+source); err != nil {
		return err
	}
	if s.guide != nil {
		if err := s.guide.Unload(domain.UnitID(unit)); err != nil {
			return err
		}
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindStopComplete, "stop sequence completed by "+source)
}

func (s *Service) ArbitrationStatus(unit string) string {
	if s.StopCompleted(unit) {
		return "completed"
	}
	return "pending"
}
