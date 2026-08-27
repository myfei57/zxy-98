package governor

import (
	"fmt"

	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

type SyncWindow struct {
	Unit  string  `json:"unit"`
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
	Gain  float64 `json:"gain"`
	At    string  `json:"at"`
}

func (s *Service) WindowOK(unit string, speed float64) bool {
	window := s.WindowFor(unit)
	return speed >= window.Lower && speed <= window.Upper
}

func (s *Service) WindowFor(unit string) SyncWindow {
	curve := s.FreshCurve(unit)
	return SyncWindow{
		Unit:  unit,
		Lower: curve.Lower,
		Upper: curve.Upper,
		Gain:  curve.Gain,
		At:    curve.At,
	}
}

func (s *Service) FreshCurve(unit string) domain.SpeedCurve {
	var curve domain.SpeedCurve
	if err := s.store.Read(store.GovernorKey(unit), &curve); err != nil {
		return s.DefaultCurve(unit)
	}
	return curve
}

func (s *Service) WindowText(unit string) string {
	window := s.WindowFor(unit)
	return fmt.Sprintf("[%.1f, %.1f]", window.Lower, window.Upper)
}
