package console

import (
	"errors"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"steelpickle/internal/domain"
	"steelpickle/internal/line"
)

type Server struct {
	line   *line.Line
	webDir string
	stream []domain.Event
}

func NewServer(ln *line.Line, webDir string) (*Server, error) {
	info, err := os.Stat(webDir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New("web root is not a directory")
	}
	s := &Server{line: ln, webDir: webDir}
	ln.Subscribe(func(ev domain.Event) {
		s.stream = append(s.stream, ev)
		if len(s.stream) > 300 {
			s.stream = append([]domain.Event(nil), s.stream[len(s.stream)-300:]...)
		}
		_ = ln.Audit().Record(ev)
	})
	return s, nil
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/api/state", s.handleState)
	r.Post("/api/weld/confirm", s.handleWeldConfirm)
	r.Post("/api/weld/splice", s.handleWeldSplice)
	r.Post("/api/weld/power", s.handleWeldPower)
	r.Get("/api/weld/seams", s.handleWeldSeams)
	r.Post("/api/weld/alarm", s.handleWeldAlarm)
	r.Post("/api/weld/clear", s.handleWeldClear)
	r.Post("/api/weld/release", s.handleWeldRelease)
	r.Post("/api/tension/calibrate", s.handleTensionCalibrate)
	r.Post("/api/tension/ramp", s.handleTensionRamp)
	r.Get("/api/tension/persisted", s.handleTensionPersisted)
	r.Post("/api/pump/start", s.handlePumpStart)
	r.Post("/api/pump/resume", s.handlePumpResume)
	r.Post("/api/pump/replenish", s.handlePumpReplenish)
	r.Post("/api/pickle/calibrate", s.handlePickleCalibrate)
	r.Post("/api/dry/heat", s.handleDryHeat)
	r.Post("/api/dry/dew", s.handleDryDew)
	r.Post("/api/dry/heat-target", s.handleDryHeatTarget)
	r.Post("/api/dry/reheat", s.handleDryReheat)
	r.Post("/api/exit/coil-change", s.handleCoilChange)
	r.Post("/api/exit/taper", s.handleExitTaper)
	r.Post("/api/exit/shear-offset", s.handleShearOffset)
	r.Post("/api/exit/weight", s.handleExitWeight)
	r.Post("/api/entry/offset", s.handleEntryOffset)
	r.Post("/api/entry/correct", s.handleEntryCorrect)
	r.Post("/api/entry/sample", s.handleEntrySample)
	r.Post("/api/strip/advance", s.handleStripAdvance)
	r.Get("/api/strip/sag", s.handleStripSag)
	r.Get("/api/strip/eta", s.handleStripETA)
	r.Post("/api/stop", s.handleStop)
	r.Post("/api/head/track", s.handleHeadTrack)
	r.Post("/api/cycle", s.handleCycle)
	r.Get("/api/audit", s.handleAudit)
	r.Get("/api/audit/summary", s.handleAuditSummary)
	r.Get("/api/events", s.handleEvents)
	r.Get("/api/report", s.handleReport)
	r.Get("/api/sequence", s.handleSequence)
	r.Post("/api/sequence/clear", s.handleSequenceClear)
	r.Handle("/*", s.staticHandler())
	return r
}
