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
	if err := s.audit.Record(domain.UnitID(unit), audit.KindBreakerOpen, "breaker opened by trip"); err != nil {
		return err
	}
	// 跳闸即泄放导叶：断路器分闸后立即把导叶关到零，抑制失去电网负荷后的转速飞升，
	// 避免转速冲到飞车保护边缘。与 arbitrate() 的停运泄放保持一致。
	if s.guide != nil {
		return s.guide.Unload(domain.UnitID(unit))
	}
	return nil
}

func (s *Service) TripText(unit string) string {
	return "trip recorded for " + unit
}
