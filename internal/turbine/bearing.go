package turbine

import "blasttrt/internal/domain"

type Bearing struct {
	Unit   domain.UnitID `json:"unit"`
	Name   string        `json:"name"`
	Temp   float64       `json:"temp"`
	Vib    float64       `json:"vib"`
	At     string        `json:"at"`
}

type bearingState struct {
	temp float64
	vib  float64
}

func (s *Service) ReportBearing(unit domain.UnitID, name string, temp float64, vib float64) error {
	s.mu.Lock()
	if s.bearings == nil {
		s.bearings = map[domain.UnitID]map[string]bearingState{}
	}
	if s.bearings[unit] == nil {
		s.bearings[unit] = map[string]bearingState{}
	}
	s.bearings[unit][name] = bearingState{temp: temp, vib: vib}
	s.mu.Unlock()
	record := Bearing{
		Unit: unit,
		Name: name,
		Temp: temp,
		Vib:  vib,
		At:   domain.NowString(),
	}
	return s.store.Write("turbine/bearing/"+unit.String()+"/"+name, record)
}

func (s *Service) BearingTemp(unit domain.UnitID, name string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bearings == nil || s.bearings[unit] == nil {
		return 0
	}
	return s.bearings[unit][name].temp
}

func (s *Service) BearingVib(unit domain.UnitID, name string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.bearings == nil || s.bearings[unit] == nil {
		return 0
	}
	return s.bearings[unit][name].vib
}

func (s *Service) Bearings(unit domain.UnitID) []Bearing {
	s.mu.Lock()
	states := s.bearings[unit]
	s.mu.Unlock()
	names := make([]string, 0, len(states))
	for name := range states {
		names = append(names, name)
	}
	sortNames(names)
	records := make([]Bearing, 0, len(names))
	for _, name := range names {
		records = append(records, Bearing{
			Unit: unit,
			Name: name,
			Temp: s.BearingTemp(unit, name),
			Vib:  s.BearingVib(unit, name),
		})
	}
	return records
}

func (s *Service) BearingAlarm(unit domain.UnitID, name string) bool {
	return s.BearingTemp(unit, name) >= 75 || s.BearingVib(unit, name) >= 0.12
}

func sortNames(names []string) {
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
}
