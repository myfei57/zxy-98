package dust

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

const HighPressure = 3.5

type Service struct {
	store     *store.Store
	audit     *audit.Service
	mu        sync.Mutex
	pressure  map[string]float64
	blowbacks map[string]int
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:     st,
		audit:     au,
		pressure:  map[string]float64{},
		blowbacks: map[string]int{},
	}
}

func (s *Service) ReportPressure(unit string, value float64) error {
	s.mu.Lock()
	s.pressure[unit] = value
	s.mu.Unlock()
	record := pressureRecord{Unit: unit, Value: value, At: nowString()}
	return s.store.Write("dust/pressure/"+unit, record)
}

func (s *Service) Pressure(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.pressure[unit]
}

func (s *Service) High(unit string) bool {
	return s.Pressure(unit) >= HighPressure
}

func (s *Service) Blowbacks(unit string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.blowbacks[unit]
}

func (s *Service) String() string {
	return fmt.Sprintf("dust(%s)", s.store.Root())
}

type pressureRecord struct {
	Unit  string  `json:"unit"`
	Value float64 `json:"value"`
	At    string  `json:"at"`
}

func nowString() string {
	return domain.NowString()
}
