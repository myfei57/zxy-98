package sync

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) ManualStop(unit string) error {
	return s.stopSequence(unit, "manual")
}

func (s *Service) GridTrip(unit string) error {
	return s.stopSequence(unit, "grid")
}

func (s *Service) stopSequence(unit string, source string) error {
	s.breaker[unit] = false
	record := domain.BreakerRecord{Unit: unit, Closed: false, At: domain.NowString()}
	if err := s.store.Write(store.SyncKey(unit), record); err != nil {
		return err
	}
	if err := s.audit.Record(domain.UnitID(unit), audit.KindBreakerOpen, "breaker opened by "+source); err != nil {
		return err
	}
	if s.guide != nil {
		_ = s.guide.Hold(domain.UnitID(unit))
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
