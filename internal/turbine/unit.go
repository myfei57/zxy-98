package turbine

import (
	"fmt"
	"sync"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/seal"
	"blasttrt/internal/store"
)

type Service struct {
	store    *store.Store
	audit    *audit.Service
	seal     *seal.Service
	mu       sync.Mutex
	state    map[domain.UnitID]domain.State
	speed    map[domain.UnitID]float64
	turning  map[domain.UnitID]bool
	alarms   map[domain.UnitID][]domain.Alarm
	bearings map[domain.UnitID]map[string]bearingState
	vib      map[domain.UnitID]map[string]float64
}

func NewService(st *store.Store, au *audit.Service) *Service {
	return &Service{
		store:   st,
		audit:   au,
		state:   map[domain.UnitID]domain.State{},
		speed:   map[domain.UnitID]float64{},
		turning: map[domain.UnitID]bool{},
		alarms:  map[domain.UnitID][]domain.Alarm{},
	}
}

func (s *Service) SetState(unit domain.UnitID, state domain.State) error {
	s.mu.Lock()
	s.state[unit] = state
	s.mu.Unlock()
	record := domain.TurbineRecord{
		Unit:    unit.String(),
		State:   state,
		Speed:   s.Speed(unit),
		Turning: s.Turning(unit),
		At:      domain.NowString(),
	}
	return s.store.Write(store.TurbineKey(unit.String()), record)
}

func (s *Service) State(unit domain.UnitID) domain.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.state[unit]
	if !ok {
		return domain.StateStopped
	}
	return state
}

func (s *Service) ReportSpeed(unit domain.UnitID, rpm float64) error {
	s.mu.Lock()
	s.speed[unit] = rpm
	s.mu.Unlock()
	return s.SetState(unit, s.State(unit))
}

func (s *Service) Speed(unit domain.UnitID) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.speed[unit]
}

func (s *Service) Running(unit domain.UnitID) bool {
	return s.State(unit) == domain.StateRunning
}

func (s *Service) AddAlarm(unit domain.UnitID, alarm domain.Alarm) error {
	s.mu.Lock()
	s.alarms[unit] = append(s.alarms[unit], alarm)
	s.mu.Unlock()
	return nil
}

func (s *Service) Alarms(unit domain.UnitID) []domain.Alarm {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]domain.Alarm(nil), s.alarms[unit]...)
}

func (s *Service) ClearAlarms(unit domain.UnitID) error {
	s.mu.Lock()
	s.alarms[unit] = nil
	s.mu.Unlock()
	return nil
}

func (s *Service) String() string {
	return fmt.Sprintf("turbine(%s)", s.store.Root())
}
