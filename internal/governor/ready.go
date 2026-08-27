package governor

import "blasttrt/internal/domain"

func (s *Service) Ready(unit string) bool {
	if s.bypass != nil && s.bypass.LatchHeld(unit) {
		return false
	}
	if s.turbine == nil {
		return true
	}
	return s.turbine.State(domain.UnitID(unit)) != domain.StateTripped
}

func (s *Service) BlockedReason(unit string) string {
	if s.bypass != nil && s.bypass.LatchHeld(unit) {
		return "bypass latch held"
	}
	if s.turbine != nil && s.turbine.State(domain.UnitID(unit)) == domain.StateTripped {
		return "unit tripped"
	}
	return "none"
}
