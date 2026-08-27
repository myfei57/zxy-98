package governor

import (
	"fmt"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) DefaultCurve(unit string) domain.SpeedCurve {
	return domain.SpeedCurve{
		Unit:  unit,
		Lower: 99.0,
		Upper: 101.0,
		Gain:  1.0,
		At:    domain.NowString(),
	}
}

func (s *Service) Recalibrate(unit string, curve domain.SpeedCurve) error {
	curve.Unit = unit
	curve.At = domain.NowString()
	if err := s.store.Write("governor/curve/stale/"+unit, curve); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindRecalibrate, fmt.Sprintf("curve [%.1f, %.1f] gain %.2f", curve.Lower, curve.Upper, curve.Gain))
}

func (s *Service) Curve(unit string) domain.SpeedCurve {
	return s.FreshCurve(unit)
}

func (s *Service) RestoreCurve(unit string) (domain.SpeedCurve, error) {
	var curve domain.SpeedCurve
	if err := s.store.Read(store.GovernorKey(unit), &curve); err != nil {
		return domain.SpeedCurve{}, err
	}
	return curve, nil
}
