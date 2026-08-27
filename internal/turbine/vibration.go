package turbine

import (
	"sort"

	"blasttrt/internal/domain"
)

type Vibration struct {
	Unit  domain.UnitID `json:"unit"`
	Band  string        `json:"band"`
	Value float64       `json:"value"`
	Limit float64       `json:"limit"`
	At    string        `json:"at"`
}

func (s *Service) ReportVibration(unit domain.UnitID, band string, value float64) error {
	s.mu.Lock()
	if s.vib == nil {
		s.vib = map[domain.UnitID]map[string]float64{}
	}
	if s.vib[unit] == nil {
		s.vib[unit] = map[string]float64{}
	}
	s.vib[unit][band] = value
	s.mu.Unlock()
	return nil
}

func (s *Service) Vibration(unit domain.UnitID, band string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.vib == nil || s.vib[unit] == nil {
		return 0
	}
	return s.vib[unit][band]
}

func (s *Service) VibrationOK(unit domain.UnitID, band string) bool {
	return s.Vibration(unit, band) < vibrationLimit(band)
}

func (s *Service) VibrationAlarm(unit domain.UnitID, band string) bool {
	return !s.VibrationOK(unit, band)
}

func (s *Service) VibrationLimit(band string) float64 {
	return vibrationLimit(band)
}

func (s *Service) VibrationBands(unit domain.UnitID) []string {
	s.mu.Lock()
	bands := make([]string, 0, len(s.vib[unit]))
	for band := range s.vib[unit] {
		bands = append(bands, band)
	}
	s.mu.Unlock()
	sort.Strings(bands)
	return bands
}

func vibrationLimit(band string) float64 {
	switch band {
	case "radial":
		return 0.09
	case "axial":
		return 0.07
	case "bearing":
		return 0.12
	default:
		return 0.1
	}
}
