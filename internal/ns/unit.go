package ns

import (
	"blasttrt/internal/domain"
)

const (
	DefaultUnitID   = "trt1"
	DefaultUnitName = "1号高炉煤气余压透平"
	DefaultRatedMW  = 18.0
	DefaultLocation = "高炉区域TRT厂房"
)

func DefaultUnits() []domain.UnitInfo {
	return []domain.UnitInfo{
		{
			ID:       domain.UnitID(DefaultUnitID),
			Name:     DefaultUnitName,
			RatedMW:  DefaultRatedMW,
			Location: DefaultLocation,
		},
	}
}

func DisplayName(id domain.UnitID) string {
	if id == domain.UnitID(DefaultUnitID) {
		return DefaultUnitName
	}
	return id.String()
}

func PlantName() string {
	return "高炉煤气余压发电站"
}

func PlantID() string {
	return "blastfurnace-trt"
}
