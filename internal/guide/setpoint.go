package guide

import (
	"fmt"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

type Setpoint struct {
	Unit    domain.UnitID `json:"unit"`
	Value   float64       `json:"value"`
	Source  string        `json:"source"`
	Version int           `json:"version"`
	At      string        `json:"at"`
}

func (s *Service) DispatchSetpoint(unit domain.UnitID, value float64) error {
	s.mu.Lock()
	s.setpoint[unit] = value
	s.setpointVersion[unit]++
	s.setpointSource[unit] = "dispatch"
	version := s.setpointVersion[unit]
	s.mu.Unlock()
	record := Setpoint{
		Unit:    unit,
		Value:   value,
		Source:  "dispatch",
		Version: version,
		At:      domain.NowString(),
	}
	if err := s.store.Write(store.SetpointKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindDispatch, fmt.Sprintf("dispatch setpoint %.3f", value))
}

func (s *Service) AdjustSetpoint(unit domain.UnitID, value float64) error {
	s.mu.Lock()
	s.setpoint[unit] = value
	s.setpointVersion[unit]++
	s.setpointSource[unit] = "governor"
	version := s.setpointVersion[unit]
	s.mu.Unlock()
	record := Setpoint{
		Unit:    unit,
		Value:   value,
		Source:  "governor",
		Version: version,
		At:      domain.NowString(),
	}
	if err := s.store.Write(store.SetpointKey(unit.String()), record); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindAdjust, fmt.Sprintf("governor adjust %.3f", value))
}

func (s *Service) Setpoint(unit domain.UnitID) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setpoint[unit]
}

func (s *Service) SetpointVersion(unit domain.UnitID) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setpointVersion[unit]
}

func (s *Service) SetpointSource(unit domain.UnitID) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.setpointSource[unit]
}

func (s *Service) LastSetpoint(unit domain.UnitID) Setpoint {
	s.mu.Lock()
	version := s.setpointVersion[unit]
	value := s.setpoint[unit]
	source := s.setpointSource[unit]
	s.mu.Unlock()
	return Setpoint{
		Unit:    unit,
		Value:   value,
		Source:  source,
		Version: version,
		At:      domain.NowString(),
	}
}
