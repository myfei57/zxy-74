package console

import (
	"encoding/json"
	"net/http"
	"strconv"

	"steelpickle/internal/domain"
	"steelpickle/internal/line"
)

func (s *Server) writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (s *Server) writeError(w http.ResponseWriter, err error) {
	s.writeJSON(w, http.StatusConflict, map[string]any{"ok": false, "error": err.Error()})
}

func floatValue(r *http.Request, name string) (float64, error) {
	return strconv.ParseFloat(r.URL.Query().Get(name), 64)
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "state": s.line.State()})
}

func (s *Server) handleWeldConfirm(w http.ResponseWriter, r *http.Request) {
	if err := s.line.WeldAndSpeedup(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeldSplice(w http.ResponseWriter, r *http.Request) {
	pos, err := floatValue(r, "pos")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.SpliceAndRefresh(pos); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeldPower(w http.ResponseWriter, r *http.Request) {
	voltage, err := floatValue(r, "voltage")
	if err != nil {
		s.writeError(w, err)
		return
	}
	current, err := floatValue(r, "current")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.SetWeldPower(voltage, current); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeldSeams(w http.ResponseWriter, r *http.Request) {
	limit := 20
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	seams, err := s.line.WeldSeams(limit)
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "seams": seams})
}

func (s *Server) handleWeldAlarm(w http.ResponseWriter, r *http.Request) {
	if err := s.line.AlarmOvercurrent(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeldClear(w http.ResponseWriter, r *http.Request) {
	if err := s.line.ClearWeldAlarm(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleWeldRelease(w http.ResponseWriter, r *http.Request) {
	if err := s.line.SpliceRelease(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTensionCalibrate(w http.ResponseWriter, r *http.Request) {
	gain, err := floatValue(r, "gain")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.RecalibrateTension(gain); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTensionRamp(w http.ResponseWriter, r *http.Request) {
	target, err := floatValue(r, "target")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.RampSpeed(target); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleTensionPersisted(w http.ResponseWriter, r *http.Request) {
	snap, ok, err := s.line.PersistedTension()
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "persisted": ok, "snapshot": snap})
}

func (s *Server) handlePumpStart(w http.ResponseWriter, r *http.Request) {
	level, err := floatValue(r, "level")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.StartAcidLoop(level); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePumpResume(w http.ResponseWriter, r *http.Request) {
	level, err := floatValue(r, "level")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.ResumeAcidLoop(level); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePumpReplenish(w http.ResponseWriter, r *http.Request) {
	volume, err := floatValue(r, "volume")
	if err != nil {
		s.writeError(w, err)
		return
	}
	target, err := floatValue(r, "target")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.ReplenishAcid(volume, target); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePickleCalibrate(w http.ResponseWriter, r *http.Request) {
	offset, err := floatValue(r, "offset")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.CalibrateAcid(offset); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDryHeat(w http.ResponseWriter, r *http.Request) {
	if err := s.line.HeatDryerAndCoil(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDryDew(w http.ResponseWriter, r *http.Request) {
	value, err := floatValue(r, "value")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.line.SetDryerDew(value)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDryHeatTarget(w http.ResponseWriter, r *http.Request) {
	temp, err := floatValue(r, "temp")
	if err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.SetDryerHeat(temp); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleDryReheat(w http.ResponseWriter, r *http.Request) {
	if err := s.line.ReheatDryer(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleCoilChange(w http.ResponseWriter, r *http.Request) {
	if err := s.line.CoilChange(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleExitTaper(w http.ResponseWriter, r *http.Request) {
	base, err := floatValue(r, "base")
	if err != nil {
		s.writeError(w, err)
		return
	}
	diameter, err := floatValue(r, "diameter")
	if err != nil {
		s.writeError(w, err)
		return
	}
	value := s.line.TaperExit(base, diameter)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "taper": value})
}

func (s *Server) handleShearOffset(w http.ResponseWriter, r *http.Request) {
	offset, err := floatValue(r, "offset")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.line.SetShearOffset(offset)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleExitWeight(w http.ResponseWriter, r *http.Request) {
	entryThick, err := floatValue(r, "entry")
	if err != nil {
		s.writeError(w, err)
		return
	}
	exitThick, err := floatValue(r, "exit")
	if err != nil {
		s.writeError(w, err)
		return
	}
	width, err := floatValue(r, "width")
	if err != nil {
		s.writeError(w, err)
		return
	}
	length, err := floatValue(r, "length")
	if err != nil {
		s.writeError(w, err)
		return
	}
	weight := s.line.CoilWeight(entryThick, exitThick, width, length)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "weight": weight})
}

func (s *Server) handleEntryOffset(w http.ResponseWriter, r *http.Request) {
	value, err := floatValue(r, "value")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.line.AlignOffset(value)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleEntryCorrect(w http.ResponseWriter, r *http.Request) {
	s.line.CorrectHead()
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleEntrySample(w http.ResponseWriter, r *http.Request) {
	value, err := floatValue(r, "value")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.line.PushHeadSample(value)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleStripAdvance(w http.ResponseWriter, r *http.Request) {
	delta, err := floatValue(r, "delta")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.line.AdvanceStrip(delta)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleStripSag(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sag": s.line.Sag()})
}

func (s *Server) handleStripETA(w http.ResponseWriter, r *http.Request) {
	target, err := floatValue(r, "target")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "eta": s.line.TrackETA(target)})
}

func (s *Server) handleStop(w http.ResponseWriter, r *http.Request) {
	if err := s.line.StopLine(); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleHeadTrack(w http.ResponseWriter, r *http.Request) {
	delta, err := floatValue(r, "delta")
	if err != nil {
		s.writeError(w, err)
		return
	}
	s.line.TrackHead(delta)
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAudit(w http.ResponseWriter, r *http.Request) {
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	kind := domain.EventKind(r.URL.Query().Get("kind"))
	var events []domain.Event
	if kind == "" {
		events = s.line.Audit().Events()
		if limit > 0 && len(events) > limit {
			events = events[len(events)-limit:]
		}
	} else {
		events = s.line.AuditQuery(kind, limit)
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "events": events})
}

func (s *Server) handleAuditSummary(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "summary": s.line.Audit().Summary()})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "events": s.stream})
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "report": s.line.RunReport()})
}

func (s *Server) handleSequence(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true, "sequence": s.line.SequenceSnapshot()})
}

func (s *Server) handleSequenceClear(w http.ResponseWriter, r *http.Request) {
	s.line.ClearSequence()
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleCycle(w http.ResponseWriter, r *http.Request) {
	in := line.CycleInput{}
	var err error
	in.CoilID = r.URL.Query().Get("coil")
	if in.CoilID == "" {
		s.writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "coil required"})
		return
	}
	if in.Target, err = floatValue(r, "target"); err != nil {
		s.writeError(w, err)
		return
	}
	if in.Level, err = floatValue(r, "level"); err != nil {
		s.writeError(w, err)
		return
	}
	if in.Voltage, err = floatValue(r, "voltage"); err != nil {
		s.writeError(w, err)
		return
	}
	if in.Current, err = floatValue(r, "current"); err != nil {
		s.writeError(w, err)
		return
	}
	if in.Speed, err = floatValue(r, "speed"); err != nil {
		s.writeError(w, err)
		return
	}
	if err := s.line.ProductionCycle(in); err != nil {
		s.writeError(w, err)
		return
	}
	s.writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
