package governor

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/bypass"
	"blasttrt/internal/domain"
	"blasttrt/internal/guide"
	"blasttrt/internal/store"
	"blasttrt/internal/turbine"
)

type Service struct {
	store  *store.Store
	audit  *audit.Service
	turbine *turbine.Service
	guide  *guide.Service
	bypass *bypass.Service
	mu     sync.Mutex
	curve  map[string]domain.SpeedCurve
	gain   map[string]float64
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store: st,
		audit: au,
		curve: map[string]domain.SpeedCurve{},
		gain:  map[string]float64{},
	}
}

func (s *Service) Bind(tb *turbine.Service, gd *guide.Service, bp *bypass.Service) {
	s.turbine = tb
	s.guide = gd
	s.bypass = bp
}

func (s *Service) RampTo(unit string, target float64) error {
	if s.turbine == nil {
		return domain.ErrNotRegistered
	}
	if err := s.turbine.Ramp(domain.UnitID(unit), target); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), "governor.ramp", fmt.Sprintf("ramp to %.1f rpm", target))
}

func (s *Service) CurrentGain(unit string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.gain[unit]
}

func (s *Service) SetGain(unit string, value float64) error {
	s.mu.Lock()
	s.gain[unit] = value
	s.mu.Unlock()
	return s.store.Write("governor/gain/"+unit, value)
}

func (s *Service) ResetGain(unit string) error {
	return s.SetGain(unit, 1)
}

func (s *Service) String() string {
	return fmt.Sprintf("governor(%s)", s.store.Root())
}
