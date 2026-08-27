package domain

import "time"

type UnitID string

type Event struct {
	ID      string `json:"id"`
	Unit    string `json:"unit"`
	Kind    string `json:"kind"`
	Message string `json:"message"`
	At      string `json:"at"`
}

type UnitStatus struct {
	Unit      UnitID  `json:"unit"`
	Name      string  `json:"name"`
	State     State   `json:"state"`
	Speed     float64 `json:"speed"`
	Opening   float64 `json:"opening"`
	Pressure  float64 `json:"pressure"`
	LatchHeld bool    `json:"latch_held"`
	Breaker   bool    `json:"breaker_closed"`
	Bypass    bool    `json:"bypass_open"`
	SealGas   bool    `json:"seal_gas_ready"`
	Turning   bool    `json:"turning"`
	UpdatedAt string  `json:"updated_at"`
}

type Alarm struct {
	Unit    UnitID `json:"unit"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Active  bool   `json:"active"`
	At      string `json:"at"`
}

type PlantInfo struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	UnitCount int    `json:"unit_count"`
}

type UnitInfo struct {
	ID       UnitID `json:"id"`
	Name     string `json:"name"`
	RatedMW  float64 `json:"rated_mw"`
	Location string `json:"location"`
}

type SpeedCurve struct {
	Unit  string  `json:"unit"`
	Lower float64 `json:"lower"`
	Upper float64 `json:"upper"`
	Gain  float64 `json:"gain"`
	At    string  `json:"at"`
}

type PressureRecord struct {
	Unit  string  `json:"unit"`
	Value float64 `json:"value"`
	At    string  `json:"at"`
}

type GasRecord struct {
	Unit     string  `json:"unit"`
	Supplied bool    `json:"supplied"`
	Pressure float64 `json:"pressure"`
	At       string  `json:"at"`
}

type LatchRecord struct {
	Unit  string `json:"unit"`
	Held  bool   `json:"held"`
	At    string `json:"at"`
}

type BreakerRecord struct {
	Unit   string `json:"unit"`
	Closed bool   `json:"closed"`
	At     string `json:"at"`
}

type TurbineRecord struct {
	Unit   string  `json:"unit"`
	State  State   `json:"state"`
	Speed  float64 `json:"speed"`
	Turning bool   `json:"turning"`
	At     string  `json:"at"`
}

type SetpointRecord struct {
	Unit    string  `json:"unit"`
	Value   float64 `json:"value"`
	Source  string  `json:"source"`
	Version int     `json:"version"`
	At      string  `json:"at"`
}

func NowString() string {
	return time.Now().Format(time.RFC3339)
}

func (u UnitID) String() string {
	return string(u)
}
