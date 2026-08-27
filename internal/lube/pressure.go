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

// ReportPressure records the live reading and persists it to disk (落盘).
// Only a persisted reading counts as durable proof that the oil pump has
// actually built pressure, so the guide-vane interlock must gate on disk, not
// on the transient in-memory value.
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

// PressureOK is the live "established" check (建立).
func (s *Service) PressureOK(unit string) bool {
	return s.Pressure(unit) >= MinPressure
}

// Durable is the persisted "落盘" check: a durable reading exists on disk and
// is above minimum. This is what the guide-vane interlock must require before
// opening — a transient in-memory value alone must never release the vanes.
func (s *Service) Durable(unit string) bool {
	persisted, err := s.PersistedPressure(unit)
	if err != nil {
		return false
	}
	return persisted >= MinPressure
}

func (s *Service) PersistedPressure(unit string) (float64, error) {
	var record domain.PressureRecord
	if err := s.store.Read(store.LubeKey(unit), &record); err != nil {
		return 0, domain.ErrNoPersist
	}
	return record.Value, nil
}

func (s *Service) Restored(unit string) (float64, error) {
	return s.PersistedPressure(unit)
}

// Restore reloads the persisted lube pressure into memory after a service
// restart so the live and on-disk readings stay consistent.
func (s *Service) Restore(unit string) error {
	value, err := s.PersistedPressure(unit)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.pressure[unit] = value
	s.mu.Unlock()
	return nil
}

func (s *Service) String() string {
	return fmt.Sprintf("lube(%s)", s.store.Root())
}
