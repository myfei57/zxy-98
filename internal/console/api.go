package console

import (
	"encoding/json"
	"net/http"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/ns"

	"github.com/go-chi/chi/v5"
)

type envelope struct {
	OK   bool        `json:"ok"`
	Data interface{} `json:"data,omitempty"`
	Err  string      `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	plantInfo := s.plant.Info()
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: map[string]any{
		"service": "blasttrt",
		"status":  "ok",
		"plant":   ns.PlantName(),
		"plant_id": ns.PlantID(),
		"units":   s.plant.Count(),
		"info":    plantInfo,
	}})
}

func (s *Server) listUnits(w http.ResponseWriter, r *http.Request) {
	filter := r.URL.Query().Get("state")
	units := s.plant.List()
	result := make([]map[string]any, 0, len(units))
	for _, unit := range units {
		item := map[string]any{
			"id":           unit.ID,
			"name":         unit.Name,
			"display_name": ns.DisplayName(unit.ID),
			"rated_mw":     unit.RatedMW,
			"location":     unit.Location,
			"state":        s.turbine.State(unit.ID).String(),
		}
		if filter != "" {
			want, ok := domain.ParseState(filter)
			if !ok || s.turbine.State(unit.ID) != want {
				continue
			}
		}
		result = append(result, item)
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: result})
}

func (s *Server) unitState(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	unit, err := s.plant.Require(domain.UnitID(id))
	if err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	status := domain.UnitStatus{
		Unit:      unit.ID,
		Name:      unit.Name,
		State:     s.turbine.State(unit.ID),
		Speed:     s.turbine.Speed(unit.ID),
		Opening:   s.guide.Opening(unit.ID),
		Pressure:  s.lube.Pressure(id),
		LatchHeld: s.dust.LatchHeld(id) || s.bypass.LatchHeld(id),
		Breaker:   s.sync.BreakerClosed(id),
		Bypass:    s.bypass.IsOpen(id),
		SealGas:   s.seal.GasReady(id),
		Turning:   s.turbine.Turning(unit.ID),
		UpdatedAt: domain.NowString(),
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: map[string]any{
		"status":     status,
		"state_name": status.State.String(),
		"state_label": status.State.ChineseName(),
		"stable":     status.State.Stable(),
		"moving":     status.State.Moving(),
	}})
}

func (s *Server) unitDetail(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.plant.Require(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	unit := domain.UnitID(id)
	bearings := make([]map[string]any, 0)
	for _, bearing := range s.turbine.Bearings(unit) {
		bearings = append(bearings, map[string]any{
			"name":   bearing.Name,
			"temp":   bearing.Temp,
			"vib":    bearing.Vib,
			"alarm":  s.turbine.BearingAlarm(unit, bearing.Name),
		})
	}
	vibration := make([]map[string]any, 0)
	for _, band := range s.turbine.VibrationBands(unit) {
		vibration = append(vibration, map[string]any{
			"band":   band,
			"value":  s.turbine.Vibration(unit, band),
			"ok":     s.turbine.VibrationOK(unit, band),
			"limit":  s.turbine.VibrationLimit(band),
		})
	}
	latestTrip, hasTrip := s.audit.Latest(unit, audit.KindTrip)
	latestShed, hasShed := s.audit.Latest(unit, audit.KindLoadShed)
	persisted, persistErr := s.lube.PersistedPressure(id)
	data := map[string]any{
		"unit":               id,
		"turbine": map[string]any{
			"state":          s.turbine.State(unit).String(),
			"speed":          s.turbine.Speed(unit),
			"speed_percent":  s.turbine.SpeedPercent(unit),
			"running":        s.turbine.Running(unit),
			"above_minimum":  s.turbine.AboveMinimum(unit),
			"at_rated":       s.turbine.AtRated(unit),
			"turning":        s.turbine.Turning(unit),
			"turning_status": s.turbine.TurningStatus(unit),
			"bearings":       bearings,
			"vibration":      vibration,
		},
		"lube": map[string]any{
			"pressure":         s.lube.Pressure(id),
			"pressure_ok":      s.lube.PressureOK(id),
			"durable":          s.lube.Durable(id),
			"persisted":        persisted,
			"persist_error":    persistErr != nil,
			"oil_level":        s.lube.OilLevel(id, "main"),
			"oil_temp":         s.lube.OilTemp(id, "main"),
			"oil_ok":           s.lube.OilOK(id),
		},
		"seal": map[string]any{
			"gas_ready":  s.seal.GasReady(id),
			"supplied":   s.seal.Supplied(id),
			"pressure":   s.seal.Pressure(id),
			"alarm":      s.seal.SealAlarm(id),
		},
		"guide": map[string]any{
			"opening":          s.guide.Opening(unit),
			"unload_percent":   s.guide.UnloadPercent(unit),
			"unloaded":         s.guide.Unloaded(unit),
			"restored_pressure": s.guide.RestoredPressure(unit),
			"setpoint":         s.guide.Setpoint(unit),
			"setpoint_version": s.guide.SetpointVersion(unit),
			"setpoint_source":  s.guide.SetpointSource(unit),
			"last_setpoint":    s.guide.LastSetpoint(unit),
			"locked":           s.guide.Locked(unit),
			"held":             s.guide.Held(unit),
			"release_status":   s.guide.ReleaseStatus(unit),
			"hold_reason":      s.guide.HoldReason(unit),
		},
		"governor": map[string]any{
			"window":           s.sync.SyncWindow(id),
			"window_text":      s.sync.WindowText(id),
			"inside_window":    s.sync.InsideWindow(id, s.turbine.SpeedPercent(unit)),
			"phase_text":       s.sync.PhaseText(id),
			"gain":             s.governor.CurrentGain(id),
			"curve":            s.governor.Curve(id),
			"ready":            s.governor.Ready(id),
			"blocked_reason":   s.governor.BlockedReason(id),
			"shed_description": s.governor.ShedDescription(id),
		},
		"sync": map[string]any{
			"breaker":           s.sync.BreakerClosed(id),
			"breaker_status":    s.sync.BreakerStatus(id),
			"arbitration":       s.sync.ArbitrationStatus(id),
			"stop_completed":    s.sync.StopCompleted(id),
			"start_permit":      s.sync.StartPermit(id),
			"trip_text":         s.sync.TripText(id),
		},
		"grid": map[string]any{
			"connected":  s.grid.Connected(id),
			"grid_status": s.grid.GridStatus(id),
			"voltage":    s.grid.Voltage(id),
			"frequency":  s.grid.Frequency(id),
			"load":       s.grid.Load(id),
		},
		"bypass": map[string]any{
			"open":       s.bypass.IsOpen(id),
			"opening":    s.bypass.Opening(id),
			"latch_held": s.bypass.LatchHeld(id),
			"pressure":   s.bypass.Pressure(id),
			"status":     s.bypass.Status(id),
		},
		"dust": map[string]any{
			"pressure":      s.dust.Pressure(id),
			"high":          s.dust.High(id),
			"latch_held":    s.dust.LatchHeld(id),
			"blowbacks":     s.dust.Blowbacks(id),
			"next_blowback": s.dust.NextBlowback(id),
			"describe":      s.dust.Describe(id),
		},
		"audit": map[string]any{
			"latest_trip": latestTrip,
			"has_trip":    hasTrip,
			"latest_shed": latestShed,
			"has_shed":    hasShed,
		},
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: data})
}

func (s *Server) unitEvents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	events, err := s.audit.Recent(domain.UnitID(id), 50)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: events})
}

func (s *Server) unitReadiness(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.plant.Require(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	data := map[string]any{
		"unit":            id,
		"lube_durable":    s.lube.Durable(id),
		"lube_ok":         s.lube.PressureOK(id),
		"seal_gas_ready":  s.seal.GasReady(id),
		"sync_window":     s.sync.SyncWindow(id),
		"phase_matched":   s.sync.PhaseCheck(id, 0.4),
		"guide_locked":    s.guide.Locked(domain.UnitID(id)),
		"bypass_latch":    s.bypass.LatchHeld(id),
		"dust_latch":      s.dust.LatchHeld(id),
		"governor_ready":  s.governor.Ready(id),
		"blocked_reason":  s.governor.BlockedReason(id),
		"start_permit":    s.sync.StartPermit(id),
		"updated_at":      domain.NowString(),
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: data})
}

func (s *Server) startUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.plant.Require(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	// 启动前置条件：润滑油压必须由现场油泵真正建立并落盘，
	// 不得在此自行塞入瞬时假值骗过导叶联锁——否则油压未建立即放开
	// 导叶，透平会干转烧瓦。此处只校验，不伪造。
	if !s.lube.PressureOK(id) || !s.lube.Durable(id) {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: domain.ErrLubeNotReady.Error()})
		return
	}
	if err := s.seal.SupplyGas(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.turbine.StartTurning(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.guide.Open(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.governor.RampTo(id, domainRatedSpeed); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if !s.sync.PhaseCheck(id, 0.4) {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: "phase deviation out of range"})
		return
	}
	if err := s.sync.CloseBreaker(id, s.turbine.SpeedPercent(domain.UnitID(id))); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.grid.Connect(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.turbine.SetState(domain.UnitID(id), domain.StateRunning); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) stopUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.plant.Require(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.sync.OpenBreaker(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.guide.Unload(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	_ = s.turbine.RampDown(domain.UnitID(id), 0)
	if err := s.seal.StopGas(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	_ = s.bypass.CloseOnStop(id)
	if err := s.turbine.StopTurning(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.turbine.SetState(domain.UnitID(id), domain.StateStopped); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) shedUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.plant.Require(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.grid.Loss(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.governor.ShedLoad(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) tripUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, err := s.plant.Require(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusNotFound, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.grid.Trip(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.sync.Trip(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.turbine.SetState(domain.UnitID(id), domain.StateTripped); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) dispatchUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Setpoint float64 `json:"setpoint"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{OK: false, Err: err.Error()})
		return
	}
	if err := s.guide.DispatchSetpoint(domain.UnitID(id), body.Setpoint); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) recalibrateUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Lower float64 `json:"lower"`
		Upper float64 `json:"upper"`
		Gain  float64 `json:"gain"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{OK: false, Err: err.Error()})
		return
	}
	curve := domain.SpeedCurve{Unit: id, Lower: body.Lower, Upper: body.Upper, Gain: body.Gain, At: domain.NowString()}
	if err := s.governor.Recalibrate(id, curve); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	_ = s.governor.SetGain(id, body.Gain)
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) listAlarms(w http.ResponseWriter, r *http.Request) {
	var alarms []domain.Alarm
	for _, unit := range s.plant.List() {
		if alarm, ok := s.dust.Alarm(unit.ID.String()); ok {
			alarms = append(alarms, alarm)
		}
		if s.bypass.LatchHeld(unit.ID.String()) {
			alarms = append(alarms, domain.Alarm{
				Unit:    unit.ID,
				Code:    "BYPASS_LATCH",
				Message: "旁通阀压力闩锁未解除",
				Active:  true,
				At:      domain.NowString(),
			})
		}
		if s.seal.SealAlarm(unit.ID.String()) {
			alarms = append(alarms, domain.Alarm{
				Unit:    unit.ID,
				Code:    "SEAL_GAS_LOW",
				Message: "轴封供气压力低",
				Active:  true,
				At:      domain.NowString(),
			})
		}
		for _, band := range s.turbine.VibrationBands(unit.ID) {
			if s.turbine.VibrationAlarm(unit.ID, band) {
				alarms = append(alarms, domain.Alarm{
					Unit:    unit.ID,
					Code:    "VIB_HIGH_" + band,
					Message: "透平振动高（" + band + "）",
					Active:  true,
					At:      domain.NowString(),
				})
			}
		}
		for _, bearing := range s.turbine.Bearings(unit.ID) {
			if s.turbine.BearingAlarm(unit.ID, bearing.Name) {
				alarms = append(alarms, domain.Alarm{
					Unit:    unit.ID,
					Code:    "BEARING_HIGH_" + bearing.Name,
					Message: "轴承温度或振动高（" + bearing.Name + "）",
					Active:  true,
					At:      domain.NowString(),
				})
			}
		}
		alarms = append(alarms, s.turbine.Alarms(unit.ID)...)
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: alarms})
}

const domainRatedSpeed = 3000.0
