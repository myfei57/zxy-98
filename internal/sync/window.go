package sync

import (
	"fmt"

	"blasttrt/internal/governor"
)

func (s *Service) SyncWindow(unit string) governor.SyncWindow {
	if s.cached == nil {
		s.cached = map[string]governor.SyncWindow{}
	}
	if window, ok := s.cached[unit]; ok {
		return window
	}
	window := s.computeWindow(unit)
	s.cached[unit] = window
	return window
}

func (s *Service) computeWindow(unit string) governor.SyncWindow {
	if s.governor == nil {
		return governor.SyncWindow{Unit: unit, Lower: 0, Upper: 0}
	}
	return s.governor.WindowFor(unit)
}

func (s *Service) WindowText(unit string) string {
	window := s.SyncWindow(unit)
	return fmt.Sprintf("[%.1f, %.1f]", window.Lower, window.Upper)
}

func (s *Service) InsideWindow(unit string, speed float64) bool {
	window := s.SyncWindow(unit)
	return speed >= window.Lower && speed <= window.Upper
}
