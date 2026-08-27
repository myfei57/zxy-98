package sync

import (
	"fmt"
)

const maxPhaseDeviation = 2.0

func (s *Service) PhaseCheck(unit string, phaseDegrees float64) bool {
	if phaseDegrees < 0 {
		phaseDegrees = -phaseDegrees
	}
	return phaseDegrees <= maxPhaseDeviation
}

func (s *Service) PhaseText(unit string) string {
	status := "matched"
	if !s.PhaseCheck(unit, maxPhaseDeviation) {
		status = "out-of-range"
	}
	return fmt.Sprintf("phase %s for %s", status, unit)
}
