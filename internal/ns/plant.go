package ns

import (
	"fmt"
	"sort"

	"blasttrt/internal/domain"
	"blasttrt/internal/store"
)

type Plant struct {
	store *store.Store
	units map[domain.UnitID]domain.UnitInfo
	info  domain.PlantInfo
}

func NewPlant(st *store.Store) (*Plant, error) {
	plant := &Plant{store: st, units: map[domain.UnitID]domain.UnitInfo{}}
	if st.Exists(store.PlantKey()) {
		var info domain.PlantInfo
		if err := st.Read(store.PlantKey(), &info); err != nil {
			return nil, err
		}
		plant.info = info
	}
	keys, err := st.List("ns/units")
	if err != nil {
		return nil, err
	}
	for _, key := range keys {
		var unit domain.UnitInfo
		if err := st.Read(key, &unit); err != nil {
			return nil, err
		}
		plant.units[unit.ID] = unit
	}
	return plant, nil
}

func (p *Plant) Register(info domain.UnitInfo) error {
	if info.ID == "" {
		return domain.ErrBadRequest
	}
	if p.info.ID == "" {
		p.info = domain.PlantInfo{
			ID:   "blastfurnace-trt",
			Name: "高炉煤气余压发电站",
		}
	}
	if err := p.store.Write(store.UnitKey(info.ID.String()), info); err != nil {
		return err
	}
	p.units[info.ID] = info
	p.info.UnitCount = len(p.units)
	return p.store.Write(store.PlantKey(), p.info)
}

func (p *Plant) Require(id domain.UnitID) (domain.UnitInfo, error) {
	unit, ok := p.units[id]
	if !ok {
		return domain.UnitInfo{}, domain.ErrNotRegistered
	}
	return unit, nil
}

func (p *Plant) List() []domain.UnitInfo {
	units := make([]domain.UnitInfo, 0, len(p.units))
	for _, unit := range p.units {
		units = append(units, unit)
	}
	sort.Slice(units, func(i, j int) bool {
		return units[i].ID < units[j].ID
	})
	return units
}

func (p *Plant) Info() domain.PlantInfo {
	return p.info
}

func (p *Plant) Count() int {
	return len(p.units)
}

func (p *Plant) String() string {
	return fmt.Sprintf("plant(%s, %d units)", p.info.ID, len(p.units))
}
