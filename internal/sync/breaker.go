package sync

import (
	"fmt"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
)

func (s *Service) CloseBreaker(unit string, speed float64) error {
	if s.governor == nil {
		return domain.ErrSpeedOutsideSync
	}
	// 并网合闸必须等转速进入同步窗口，避免带转速差冲击电网。
	if !s.InsideWindow(unit, speed) {
		return domain.ErrSpeedOutsideSync
	}
	if err := s.SetBreaker(unit, true); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBreakerClose, fmt.Sprintf("breaker closed at %.1f%% rated speed", speed))
}

func (s *Service) OpenBreaker(unit string) error {
	if err := s.SetBreaker(unit, false); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBreakerOpen, "breaker opened")
}

func (s *Service) BreakerStatus(unit string) string {
	if s.BreakerClosed(unit) {
		return "closed"
	}
	return "open"
}
