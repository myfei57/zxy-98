package grid

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/store"
)

type Service struct {
	store      *store.Store
	audit      *audit.Service
	mu         sync.Mutex
	voltage    map[string]float64
	frequency  map[string]float64
	connected  map[string]bool
	load       map[string]float64
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:     st,
		audit:     au,
		voltage:   map[string]float64{},
		frequency: map[string]float64{},
		connected: map[string]bool{},
		load:      map[string]float64{},
	}
}

func (s *Service) ReportVoltage(unit string, value float64) error {
	s.mu.Lock()
	s.voltage[unit] = value
	s.mu.Unlock()
	return s.store.Write("grid/voltage/"+unit, value)
}

func (s *Service) Voltage(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.voltage[unit]
}

func (s *Service) ReportFrequency(unit string, value float64) error {
	s.mu.Lock()
	s.frequency[unit] = value
	s.mu.Unlock()
	return s.store.Write("grid/frequency/"+unit, value)
}

func (s *Service) Frequency(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.frequency[unit]
}

func (s *Service) Connect(unit string) error {
	s.mu.Lock()
	s.connected[unit] = true
	s.mu.Unlock()
	return s.store.Write("grid/connected/"+unit, true)
}

func (s *Service) Disconnect(unit string) error {
	s.mu.Lock()
	s.connected[unit] = false
	s.mu.Unlock()
	return s.store.Write("grid/connected/"+unit, false)
}

func (s *Service) Connected(unit string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.connected[unit]
}

func (s *Service) String() string {
	return fmt.Sprintf("grid(%s)", s.store.Root())
}
