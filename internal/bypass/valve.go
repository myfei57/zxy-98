package bypass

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
	opened   map[string]bool
	pressure map[string]float64
	latch    map[string]bool
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:    st,
		audit:    au,
		opened:   map[string]bool{},
		pressure: map[string]float64{},
		latch:    map[string]bool{},
	}
}

func (s *Service) Open(unit string) error {
	if s.LatchHeld(unit) {
		return domain.ErrBypassLatchHeld
	}
	s.mu.Lock()
	s.opened[unit] = true
	s.mu.Unlock()
	record := valveRecord{Unit: unit, Open: true, At: domain.NowString()}
	if err := s.store.Write(store.BypassKey(unit), record); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBypassOpen, "bypass valve opened")
}

func (s *Service) Close(unit string) error {
	s.mu.Lock()
	s.opened[unit] = false
	s.mu.Unlock()
	record := valveRecord{Unit: unit, Open: false, At: domain.NowString()}
	if err := s.store.Write(store.BypassKey(unit), record); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBypassClose, "bypass valve closed")
}

func (s *Service) IsOpen(unit string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.opened[unit]
}

func (s *Service) Opening(unit string) float64 {
	if s.IsOpen(unit) {
		return 1
	}
	return 0
}

func (s *Service) String() string {
	return fmt.Sprintf("bypass(%s)", s.store.Root())
}

type valveRecord struct {
	Unit string `json:"unit"`
	Open bool   `json:"open"`
	At   string `json:"at"`
}
