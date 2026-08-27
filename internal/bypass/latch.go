package bypass

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) Latch(unit string) error {
	s.mu.Lock()
	s.latch[unit] = true
	s.mu.Unlock()
	record := domain.LatchRecord{Unit: unit, Held: true, At: domain.NowString()}
	if err := s.store.Write(store.BypassLatchKey(unit), record); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBypassLatch, "bypass latch set after pressure spike")
}

func (s *Service) LatchHeld(unit string) bool {
	s.mu.Lock()
	inMemory := s.latch[unit]
	s.mu.Unlock()
	if inMemory {
		return true
	}
	var record domain.LatchRecord
	if err := s.store.Read(store.BypassLatchKey(unit), &record); err != nil {
		return false
	}
	return record.Held
}

func (s *Service) ClearLatch(unit string) error {
	s.mu.Lock()
	s.latch[unit] = false
	s.mu.Unlock()
	if err := s.store.Remove(store.BypassLatchKey(unit)); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindBypassClear, "bypass latch cleared")
}

func (s *Service) RecoverPressure(unit string) error {
	if s.Pressure(unit) <= 1.5 {
		return s.ClearLatch(unit)
	}
	return nil
}
