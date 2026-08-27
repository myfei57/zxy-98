package seal

import (
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

type SealStatus struct {
	Unit     string  `json:"unit"`
	GasReady bool    `json:"gas_ready"`
	Supplied bool    `json:"supplied"`
	Pressure float64 `json:"pressure"`
	At       string  `json:"at"`
}

func (s *Service) Status(unit string) SealStatus {
	return SealStatus{
		Unit:     unit,
		GasReady: s.GasReady(unit),
		Supplied: s.Supplied(unit),
		Pressure: s.Pressure(unit),
		At:       domain.NowString(),
	}
}

func (s *Service) Restore(unit string) error {
	var record domain.GasRecord
	if err := s.store.Read(store.SealKey(unit), &record); err != nil {
		return err
	}
	s.mu.Lock()
	s.supplied[unit] = record.Supplied
	s.pressure[unit] = record.Pressure
	s.mu.Unlock()
	return nil
}

func (s *Service) SealAlarm(unit string) bool {
	return s.GasReady(unit) && s.Pressure(unit) < 0.03
}
