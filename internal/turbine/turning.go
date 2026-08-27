package turbine

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/seal"
)

func (s *Service) BindSeal(sv *seal.Service) {
	s.seal = sv
}

func (s *Service) StartTurning(unit domain.UnitID) error {
	if s.seal == nil {
		return domain.ErrSealNotReady
	}
	// 轴封供气必须先建立，否则盘车转动时煤气会顺轴封漏入轴承箱污染润滑油。
	if !s.seal.Supplied(unit.String()) {
		return domain.ErrSealNotReady
	}
	s.mu.Lock()
	s.turning[unit] = true
	s.mu.Unlock()
	if err := s.SetState(unit, domain.StateStopped); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindTurningStart, "turning gear engaged")
}

func (s *Service) StopTurning(unit domain.UnitID) error {
	s.mu.Lock()
	s.turning[unit] = false
	s.mu.Unlock()
	if err := s.SetState(unit, s.State(unit)); err != nil {
		return err
	}
	return s.audit.Record(unit, audit.KindTurningStop, "turning gear disengaged")
}

func (s *Service) Turning(unit domain.UnitID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.turning[unit]
}

func (s *Service) TurningStatus(unit domain.UnitID) string {
	if s.Turning(unit) {
		return "engaged"
	}
	return "released"
}
