package audit

import (
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"blasttrt/internal/domain"
	"blasttrt/internal/store"

	"github.com/google/uuid"
)

type Service struct {
	store *store.Store
}

func NewService(st *store.Store) *Service {
	return &Service{store: st}
}

func (s *Service) Record(unit domain.UnitID, kind string, message string) error {
	event := domain.Event{
		ID:      uuid.NewString(),
		Unit:    unit.String(),
		Kind:    kind,
		Message: message,
		At:      time.Now().UTC().Format(time.RFC3339Nano),
	}
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	key := store.AuditKey(unit.String()) + "/" + event.ID
	return s.store.Write(key, string(data))
}

func (s *Service) Recent(unit domain.UnitID, limit int) ([]domain.Event, error) {
	keys, err := s.store.List(store.AuditPrefix() + "/" + unit.String())
	if err != nil {
		return nil, err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(keys)))
	if limit <= 0 || len(keys) < limit {
		limit = len(keys)
	}
	events := make([]domain.Event, 0, limit)
	for _, key := range keys[:limit] {
		var raw string
		if err := s.store.Read(key, &raw); err != nil {
			return nil, err
		}
		var event domain.Event
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func (s *Service) Count(unit domain.UnitID, kind string) (int, error) {
	keys, err := s.store.List(store.AuditPrefix() + "/" + unit.String())
	if err != nil {
		return 0, err
	}
	count := 0
	for _, key := range keys {
		var raw string
		if err := s.store.Read(key, &raw); err != nil {
			return 0, err
		}
		var event domain.Event
		if err := json.Unmarshal([]byte(raw), &event); err != nil {
			return 0, err
		}
		if event.Kind == kind {
			count++
		}
	}
	return count, nil
}

func (s *Service) Latest(unit domain.UnitID, kind string) (domain.Event, bool) {
	events, err := s.Recent(unit, 200)
	if err != nil {
		return domain.Event{}, false
	}
	for _, event := range events {
		if event.Kind == kind {
			return event, true
		}
	}
	return domain.Event{}, false
}

func (s *Service) Clear(unit domain.UnitID) error {
	return s.store.Clean(store.AuditPrefix() + "/" + unit.String())
}

func (s *Service) Store() *store.Store {
	return s.store
}

func (s *Service) String() string {
	return fmt.Sprintf("audit(%s)", s.store.Root())
}
