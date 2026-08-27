package bypass

import "blasttrt/internal/domain"

type ValveStatus struct {
	Unit      string  `json:"unit"`
	Open      bool    `json:"open"`
	LatchHeld bool    `json:"latch_held"`
	Pressure  float64 `json:"pressure"`
	At        string  `json:"at"`
}

func (s *Service) ReportPressure(unit string, value float64) error {
	s.mu.Lock()
	s.pressure[unit] = value
	s.mu.Unlock()
	record := pressureRecord{Unit: unit, Value: value, At: domain.NowString()}
	return s.store.Write("bypass/pressure/"+unit, record)
}

func (s *Service) Pressure(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pressure[unit]
}

func (s *Service) Status(unit string) ValveStatus {
	return ValveStatus{
		Unit:      unit,
		Open:      s.IsOpen(unit),
		LatchHeld: s.LatchHeld(unit),
		Pressure:  s.Pressure(unit),
		At:        domain.NowString(),
	}
}

func (s *Service) CloseOnStop(unit string) error {
	if !s.IsOpen(unit) {
		return nil
	}
	return s.Close(unit)
}

type pressureRecord struct {
	Unit  string  `json:"unit"`
	Value float64 `json:"value"`
	At    string  `json:"at"`
}
