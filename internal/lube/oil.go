package lube

import "blasttrt/internal/domain"

type OilRecord struct {
	Unit  string  `json:"unit"`
	Tank  string  `json:"tank"`
	Level float64 `json:"level"`
	Temp  float64 `json:"temp"`
	At    string  `json:"at"`
}

type oilState struct {
	level float64
	temp  float64
}

func (s *Service) ReportOil(unit string, tank string, level float64, temp float64) error {
	s.mu.Lock()
	state, ok := s.oil[unit]
	if !ok {
		state = oilState{}
		s.oil[unit] = state
	}
	state.level = level
	state.temp = temp
	s.oil[unit] = state
	s.mu.Unlock()
	record := OilRecord{
		Unit:  unit,
		Tank:  tank,
		Level: level,
		Temp:  temp,
		At:    storeNow(),
	}
	return s.store.Write("lube/oil/"+unit+"/"+tank, record)
}

func (s *Service) OilLevel(unit string, tank string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.oil[unit]
	if !ok {
		return 0
	}
	return state.level
}

func (s *Service) OilTemp(unit string, tank string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.oil[unit]
	if !ok {
		return 0
	}
	return state.temp
}

func (s *Service) OilOK(unit string) bool {
	return s.OilLevel(unit, "main") >= 0.5 && s.OilTemp(unit, "main") <= 65
}

func storeNow() string {
	return domain.NowString()
}
