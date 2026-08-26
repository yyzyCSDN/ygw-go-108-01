package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"

	"shipengine/internal/engine"
	"shipengine/internal/event"
)

type commandRequest struct {
	ID string `json:"id"`
}

type telemetryRequest struct {
	ID       string  `json:"id"`
	State    string  `json:"state"`
	Speed    int     `json:"speed"`
	Pressure float64 `json:"pressure"`
	OilTemp  float64 `json:"oil_temp"`
	Coolant  float64 `json:"coolant"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func (a *App) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	path := filepath.Join("web", "console.html")
	body, err := os.ReadFile(path)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "console page missing"})
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

func (a *App) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"engines": a.eng.EngineCount(),
	})
}

func (a *App) handleSummary(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, a.con.Summary())
}

func (a *App) handleEvents(w http.ResponseWriter, r *http.Request) {
	events := a.con.Events(32)
	out := make([]map[string]any, 0, len(events))
	for _, ev := range events {
		out = append(out, map[string]any{
			"id":   ev.ID,
			"seq":  ev.Seq,
			"kind": string(ev.Kind),
			"at":   ev.At.Format("2006-01-02T15:04:05.000Z"),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": out})
}

func (a *App) handleVersion(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version": version,
		"build":   BuildInfo(),
	})
}

func (a *App) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	var req telemetryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if !a.eng.Registered(req.ID) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "engine not registered"})
		return
	}
	if req.Speed != 0 && !engine.ValidRPM(req.Speed) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "speed out of range"})
		return
	}
	if err := a.con.Telemetry(req.ID, req.Pressure, req.OilTemp, req.Coolant); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if req.State != "" {
		a.bus.Publish(req.ID, event.KindEngineState, engine.StateEvent{
			ID:    req.ID,
			State: engine.State(req.State),
			Speed: req.Speed,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (a *App) commandHandler(action string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method not allowed"})
			return
		}
		var req commandRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		if req.ID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": "id required"})
			return
		}
		if err := a.con.Command(action, req.ID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": action, "id": req.ID})
	}
}
