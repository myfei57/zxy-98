package dust

import (
	"fmt"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
)

func (s *Service) Blowback(unit string) error {
	s.mu.Lock()
	s.blowbacks[unit]++
	s.mu.Unlock()
	return s.audit.Record(domain.UnitID(unit), audit.KindDustBlowback, "bag filter blowback completed")
}

func (s *Service) ResetPressure(unit string) error {
	return s.ReportPressure(unit, 0)
}

func (s *Service) NextBlowback(unit string) int {
	return s.Blowbacks(unit) + 1
}

func (s *Service) Describe(unit string) string {
	state := "normal"
	if s.LatchHeld(unit) {
		state = "latched"
	}
	return fmt.Sprintf("unit %s pressure %.2f kPa state %s", unit, s.Pressure(unit), state)
}
