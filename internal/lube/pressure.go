package lube

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

const MinPressure = 0.28

type Service struct {
	store    *store.Store
	audit    *audit.Service
	mu       sync.Mutex
	pressure map[string]float64
	oil      map[string]oilState
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:    st,
		audit:    au,
		pressure: map[string]float64{},
		oil:      map[string]oilState{},
	}
}

func (s *Service) ReportPressure(unit string, value float64) error {
	s.mu.Lock()
	s.pressure[unit] = value
	s.mu.Unlock()
	record := domain.PressureRecord{
		Unit:  unit,
		Value: value,
		At:    domain.NowString(),
	}
	if err := s.store.Write(store.LubeKey(unit), record); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindLubePressure, fmt.Sprintf("lube pressure %.2f MPa", value))
}

func (s *Service) Pressure(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pressure[unit]
}

func (s *Service) PressureOK(unit string) bool {
	return s.Pressure(unit) >= MinPressure
}

func (s *Service) Durable(unit string) bool {
	return s.store.Exists(store.LubeKey(unit))
}

func (s *Service) PersistedPressure(unit string) (float64, error) {
	var record domain.PressureRecord
	if err := s.store.Read(store.LubeKey(unit), &record); err != nil {
		return 0, err
	}
	return record.Value, nil
}

func (s *Service) Restored(unit string) (float64, error) {
	value, err := s.PersistedPressure(unit)
	if err != nil {
		return 0, domain.ErrNoPersist
	}
	s.mu.Lock()
	s.pressure[unit] = value
	s.mu.Unlock()
	return value, nil
}

func (s *Service) String() string {
	return fmt.Sprintf("lube(%s)", s.store.Root())
}
