package governor

import (
	"fmt"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
)

func (s *Service) AutoAdjust(unit string) error {
	if s.turbine == nil || s.guide == nil {
		return domain.ErrNotRegistered
	}
	speed := s.turbine.Speed(domain.UnitID(unit))
	target := s.targetFor(unit, speed)
	if err := s.guide.RawSetpoint(domain.UnitID(unit), target, "governor"); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindAdjust, fmt.Sprintf("auto adjust to %.3f at speed %.1f", target, speed))
}

func (s *Service) targetFor(unit string, speed float64) float64 {
	window := s.WindowFor(unit)
	deviation := (speed - 50) / 50
	target := 0.3 + deviation*window.Gain
	if target < 0.05 {
		return 0.05
	}
	if target > 0.95 {
		return 0.95
	}
	return target
}

func (s *Service) AdjustNow(unit string) (float64, error) {
	if err := s.AutoAdjust(unit); err != nil {
		return 0, err
	}
	if s.guide == nil {
		return 0, domain.ErrNotRegistered
	}
	return s.guide.Setpoint(domain.UnitID(unit)), nil
}
