package turbine

import "blasttrt/internal/domain"

const (
	RatedSpeed = 3000.0
	MinSpeed   = 400.0
)

func (s *Service) Ramp(unit domain.UnitID, target float64) error {
	current := s.Speed(unit)
	if target < current {
		return nil
	}
	step := 50.0
	for rpm := current + step; rpm <= target+step; rpm += step {
		value := rpm
		if value > target {
			value = target
		}
		if err := s.ReportSpeed(unit, value); err != nil {
			return err
		}
		if value >= target {
			break
		}
	}
	return nil
}

func (s *Service) RampDown(unit domain.UnitID, target float64) error {
	current := s.Speed(unit)
	step := 80.0
	for rpm := current - step; rpm >= target-step; rpm -= step {
		value := rpm
		if value < target {
			value = target
		}
		if err := s.ReportSpeed(unit, value); err != nil {
			return err
		}
		if value <= target {
			break
		}
	}
	return nil
}

func (s *Service) AboveMinimum(unit domain.UnitID) bool {
	return s.Speed(unit) >= MinSpeed
}

func (s *Service) AtRated(unit domain.UnitID) bool {
	return s.Speed(unit) >= RatedSpeed-20 && s.Speed(unit) <= RatedSpeed+20
}

func (s *Service) SpeedPercent(unit domain.UnitID) float64 {
	return s.Speed(unit) / RatedSpeed * 100
}
