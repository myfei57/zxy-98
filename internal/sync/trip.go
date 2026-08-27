package sync

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
)

func (s *Service) Trip(unit string) error {
	if err := s.audit.Record(domain.UnitID(unit), audit.KindTrip, "generator protection trip"); err != nil {
		return err
	}
	if err := s.SetBreaker(unit, false); err != nil {
		return err
	}
	if s.governor != nil {
		if err := s.governor.UnloadOnTrip(unit); err != nil {
			return err
		}
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBreakerOpen, "breaker opened by trip")
}

func (s *Service) TripText(unit string) string {
	return "trip recorded for " + unit
}
