package sync

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/governor"
	"blasttrt/internal/guide"
	"blasttrt/internal/store"
)

type Service struct {
	store   *store.Store
	audit   *audit.Service
	governor *governor.Service
	guide   *guide.Service
	mu      sync.Mutex
	breaker map[string]bool
	stopDone map[string]bool
	cached  map[string]governor.SyncWindow
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:    st,
		audit:    au,
		breaker:  map[string]bool{},
		stopDone: map[string]bool{},
	}
}

func (s *Service) Bind(gv *governor.Service, gd *guide.Service) {
	s.governor = gv
	s.guide = gd
}

func (s *Service) BreakerClosed(unit string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.breaker[unit]
}

func (s *Service) SetBreaker(unit string, closed bool) error {
	s.mu.Lock()
	s.breaker[unit] = closed
	s.mu.Unlock()
	record := domain.BreakerRecord{Unit: unit, Closed: closed, At: domain.NowString()}
	return s.store.Write(store.SyncKey(unit), record)
}

func (s *Service) Restore(unit string) error {
	var record domain.BreakerRecord
	if err := s.store.Read(store.SyncKey(unit), &record); err != nil {
		return err
	}
	s.mu.Lock()
	s.breaker[unit] = record.Closed
	s.mu.Unlock()
	return nil
}

func (s *Service) StopCompleted(unit string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stopDone[unit]
}

func (s *Service) StartPermit(unit string) bool {
	return !s.BreakerClosed(unit) && !s.StopCompleted(unit)
}

func (s *Service) String() string {
	return fmt.Sprintf("sync(%s)", s.store.Root())
}
