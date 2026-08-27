package seal

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

type Service struct {
	store    *store.Store
	audit    *audit.Service
	mu       sync.Mutex
	supplied map[string]bool
	pressure map[string]float64
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:    st,
		audit:    au,
		supplied: map[string]bool{},
		pressure: map[string]float64{},
	}
}

func (s *Service) SupplyGas(unit string) error {
	record := domain.GasRecord{
		Unit:     unit,
		Supplied: true,
		Pressure: s.Pressure(unit),
		At:       domain.NowString(),
	}
	if err := s.store.Write(store.SealKey(unit), record); err != nil {
		return err
	}
	s.mu.Lock()
	s.supplied[unit] = true
	s.mu.Unlock()
	return s.audit.Record(domain.UnitID(unit), audit.KindSealGas, "seal gas supplied")
}

func (s *Service) StopGas(unit string) error {
	if err := s.store.Remove(store.SealKey(unit)); err != nil {
		return err
	}
	s.mu.Lock()
	s.supplied[unit] = false
	s.mu.Unlock()
	return s.audit.Record(domain.UnitID(unit), audit.KindSealStop, "seal gas stopped")
}

func (s *Service) GasReady(unit string) bool {
	s.mu.Lock()
	supplied := s.supplied[unit]
	s.mu.Unlock()
	if !supplied {
		return false
	}
	return s.store.Exists(store.SealKey(unit))
}

func (s *Service) Supplied(unit string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.supplied[unit]
}

func (s *Service) ReportPressure(unit string, value float64) error {
	s.mu.Lock()
	s.pressure[unit] = value
	s.mu.Unlock()
	record := domain.GasRecord{
		Unit:     unit,
		Supplied: s.Supplied(unit),
		Pressure: value,
		At:       domain.NowString(),
	}
	return s.store.Write("seal/pressure/"+unit, record)
}

func (s *Service) Pressure(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pressure[unit]
}

func (s *Service) String() string {
	return fmt.Sprintf("seal(%s)", s.store.Root())
}
