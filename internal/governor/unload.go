package governor

import (
	"fmt"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
)

func (s *Service) ShedLoad(unit string) error {
	if s.bypass == nil || s.guide == nil {
		return domain.ErrNotRegistered
	}
	if err := s.audit.Record(domain.UnitID(unit), audit.KindLoadShed, "grid load shed detected"); err != nil {
		return err
	}
	if err := s.bypass.Open(unit); err != nil {
		return err
	}
	return s.guide.Unload(domain.UnitID(unit))
}

func (s *Service) UnloadOnTrip(unit string) error {
	if s.guide == nil {
		return domain.ErrNotRegistered
	}
	if err := s.guide.Unload(domain.UnitID(unit)); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindGuideUnload, "vanes unloaded after trip")
}

func (s *Service) ShedDescription(unit string) string {
	return fmt.Sprintf("shed sequence for %s", unit)
}
