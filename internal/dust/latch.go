package dust

import (
	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

func (s *Service) SetLatch(unit string) error {
	record := domain.LatchRecord{Unit: unit, Held: true, At: domain.NowString()}
	if err := s.store.Write(store.DustKey(unit), record); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindDustAlarm, "dust differential pressure latch set")
}

func (s *Service) LatchHeld(unit string) bool {
	var record domain.LatchRecord
	if err := s.store.Read(store.DustKey(unit), &record); err != nil {
		return false
	}
	return record.Held
}

func (s *Service) ClearLatch(unit string) error {
	if err := s.store.Remove(store.DustKey(unit)); err != nil {
		return err
	}
	return s.audit.Record(domain.UnitID(unit), audit.KindDustClear, "dust latch cleared")
}

func (s *Service) RecoverPressure(unit string) error {
	if !s.High(unit) {
		return s.ClearLatch(unit)
	}
	return nil
}

func (s *Service) Alarm(unit string) (domain.Alarm, bool) {
	if !s.LatchHeld(unit) {
		return domain.Alarm{}, false
	}
	return domain.Alarm{
		Unit:    domain.UnitID(unit),
		Code:    "DUST_DP_HIGH",
		Message: "布袋除尘器压差高联锁动作",
		Active:  true,
		At:      domain.NowString(),
	}, true
}
