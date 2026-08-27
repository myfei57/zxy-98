package console

import (
	"encoding/json"
	"net/http"

	"blasttrt/internal/audit"
	"blasttrt/internal/domain"
	"blasttrt/internal/store"

	"github.com/go-chi/chi/v5"
)

func (s *Server) manualStop(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.sync.ManualStop(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) gridTrip(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.sync.GridTrip(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) adjustUnit(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	setpoint, err := s.governor.AdjustNow(id)
	if err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: setpoint})
}

func (s *Server) resetGain(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.governor.ResetGain(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) vaneControl(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Action string `json:"action"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{OK: false, Err: err.Error()})
		return
	}
	unit := domain.UnitID(id)
	if body.Action == "open" {
		if err := s.guide.Open(unit); err != nil {
			writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
			return
		}
	} else if body.Action == "close" {
		if err := s.guide.Close(unit); err != nil {
			writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
			return
		}
	} else if body.Action == "hold" {
		if err := s.guide.Hold(unit); err != nil {
			writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
			return
		}
	} else if body.Action == "release" {
		if err := s.guide.Release(unit); err != nil {
			writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
			return
		}
	} else {
		writeJSON(w, http.StatusBadRequest, envelope{OK: false, Err: domain.ErrBadRequest.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) telemetry(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var body struct {
		Speed       float64 `json:"speed"`
		Opening     float64 `json:"opening"`
		LubePressure float64 `json:"lube_pressure"`
		Voltage     float64 `json:"voltage"`
		Frequency   float64 `json:"frequency"`
		Load        float64 `json:"load"`
		SealPressure float64 `json:"seal_pressure"`
		BypassPressure float64 `json:"bypass_pressure"`
		DustPressure float64 `json:"dust_pressure"`
		Bearing     bearingTelemetry `json:"bearing"`
		Vibration   vibrationTelemetry `json:"vibration"`
		Oil         oilTelemetry `json:"oil"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, envelope{OK: false, Err: err.Error()})
		return
	}
	unit := domain.UnitID(id)
	if body.Speed > 0 {
		_ = s.turbine.ReportSpeed(unit, body.Speed)
	}
	if body.Opening > 0 {
		_ = s.guide.SetOpening(unit, body.Opening)
	}
	if body.LubePressure > 0 {
		_ = s.lube.ReportPressure(id, body.LubePressure)
	}
	if body.Voltage > 0 {
		_ = s.grid.ReportVoltage(id, body.Voltage)
	}
	if body.Frequency > 0 {
		_ = s.grid.ReportFrequency(id, body.Frequency)
	}
	if body.Load > 0 {
		_ = s.grid.ReportLoad(id, body.Load)
	}
	if body.SealPressure > 0 {
		_ = s.seal.ReportPressure(id, body.SealPressure)
	}
	if body.BypassPressure > 0 {
		_ = s.bypass.ReportPressure(id, body.BypassPressure)
	}
	if body.DustPressure > 0 {
		_ = s.dust.ReportPressure(id, body.DustPressure)
	}
	if body.Bearing.Name != "" {
		_ = s.turbine.ReportBearing(unit, body.Bearing.Name, body.Bearing.Temp, body.Bearing.Vib)
	}
	if body.Vibration.Band != "" {
		_ = s.turbine.ReportVibration(unit, body.Vibration.Band, body.Vibration.Value)
		if s.turbine.VibrationAlarm(unit, body.Vibration.Band) {
			_ = s.turbine.AddAlarm(unit, domain.Alarm{
				Unit:    unit,
				Code:    "VIB_HIGH_" + body.Vibration.Band,
				Message: "透平振动高（" + body.Vibration.Band + "）",
				Active:  true,
				At:      domain.NowString(),
			})
		}
	}
	if body.Oil.Tank != "" {
		_ = s.lube.ReportOil(id, body.Oil.Tank, body.Oil.Level, body.Oil.Temp)
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) dustBlowback(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.dust.Blowback(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	_ = s.dust.ResetPressure(id)
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) dustLatch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.dust.SetLatch(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) dustRecover(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.dust.RecoverPressure(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) bypassLatch(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.bypass.Latch(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) bypassRecover(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.bypass.RecoverPressure(id); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) clearAlarms(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.turbine.ClearAlarms(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) clearEvents(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := s.audit.Clear(domain.UnitID(id)); err != nil {
		writeJSON(w, http.StatusConflict, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true})
}

func (s *Server) auditKinds(w http.ResponseWriter, r *http.Request) {
	kinds := make([]map[string]string, 0)
	for _, kind := range audit.AllKinds() {
		known := "unknown"
		if audit.IsKnownKind(kind) {
			known = "known"
		}
		kinds = append(kinds, map[string]string{"kind": kind, "label": audit.KindLabel(kind), "status": known})
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: kinds})
}

func (s *Server) storeSnapshot(w http.ResponseWriter, r *http.Request) {
	snapshot, err := s.store.Snapshot("")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{OK: false, Err: err.Error()})
		return
	}
	count, _ := s.store.Count("")
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: map[string]any{
		"root":    snapshot.Root,
		"files":   snapshot.Files,
		"count":   count,
		"has_any": s.store.HasAny(""),
	}})
}

func (s *Server) backup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		To string `json:"to"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.To == "" {
		writeJSON(w, http.StatusBadRequest, envelope{OK: false, Err: domain.ErrBadRequest.Error()})
		return
	}
	dst, err := store.New(body.To)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{OK: false, Err: err.Error()})
		return
	}
	copied, err := s.store.CopyTo(dst, "")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, envelope{OK: false, Err: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, envelope{OK: true, Data: map[string]int{"copied": copied}})
}

type bearingTelemetry struct {
	Name string  `json:"name"`
	Temp float64 `json:"temp"`
	Vib  float64 `json:"vib"`
}

type vibrationTelemetry struct {
	Band  string  `json:"band"`
	Value float64 `json:"value"`
}

type oilTelemetry struct {
	Tank  string  `json:"tank"`
	Level float64 `json:"level"`
	Temp  float64 `json:"temp"`
}
