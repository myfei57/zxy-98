package grid

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
)

func (s *Service) ReportLoad(unit string, mw float64) error {
	s.mu.Lock()
	s.load[unit] = mw
	s.mu.Unlock()
	return s.store.Write("grid/load/"+unit, mw)
}

func (s *Service) Load(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.load[unit]
}

func (s *Service) Loss(unit string) error {
	if err := s.Disconnect(unit); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindLoadShed, "grid load loss detected")
}

func (s *Service) Trip(unit string) error {
	if err := s.Disconnect(unit); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindTrip, "grid breaker trip from grid side")
}

func (s *Service) GridStatus(unit string) string {
	if s.Connected(unit) {
		return "connected"
	}
	return "disconnected"
}
