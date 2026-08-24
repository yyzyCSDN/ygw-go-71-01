package main

import (
	"encoding/json"
	"net/http"
	"os"
	"time"

	"greenhouse/internal/model"
	"greenhouse/internal/service"
)

func newMux(svc *service.Service) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", consoleHandler)
	mux.HandleFunc("GET /healthz", healthHandler(svc))
	mux.HandleFunc("GET /api/status", statusHandler(svc))
	mux.HandleFunc("POST /api/seasons", seasonHandler(svc))
	mux.HandleFunc("POST /api/zones/{id}/rotate", rotateHandler(svc))
	mux.HandleFunc("POST /api/calibrate", calibrateHandler(svc))
	mux.HandleFunc("POST /api/irrigate", irrigateHandler(svc))
	mux.HandleFunc("POST /api/recover", recoverHandler(svc))
	mux.HandleFunc("POST /api/debug/fail-device", failDeviceHandler(svc))
	mux.HandleFunc("POST /api/debug/fail-writeback", failWritebackHandler(svc))
	return mux
}

func consoleHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	candidates := []string{"web/console.html", "console.html"}
	for _, candidate := range candidates {
		data, err := os.ReadFile(candidate)
		if err == nil {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(data)
			return
		}
	}
	writeError(w, http.StatusInternalServerError, os.ErrNotExist)
}

func statusHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, svc.Status())
	}
}

func seasonHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Season string `json:"season"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		season, err := model.ParseSeason(request.Season)
		if err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		if err := svc.Batch.SetSeason(season); err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"season": string(season)})
	}
}

func rotateHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		zoneID := r.PathValue("id")
		var request struct {
			Crop          string  `json:"crop"`
			MoistureTarget float64 `json:"moisture_target"`
			VolumePerM2   float64 `json:"volume_per_m2"`
			IntervalHours int     `json:"interval_hours"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		plan, err := svc.Batch.ReplacePlan(zoneID, request.Crop, request.MoistureTarget, request.VolumePerM2, 1.0, request.IntervalHours)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, plan)
	}
}

func calibrateHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			SensorID string  `json:"sensor_id"`
			Slope    float64 `json:"slope"`
			Offset   float64 `json:"offset"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		entry, err := svc.Sensor.Calibrate(request.SensorID, request.Slope, request.Offset)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, entry)
	}
}

func irrigateHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			ZoneID string `json:"zone_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		record, err := svc.Irrig.Irrigate(request.ZoneID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, record)
	}
}

func recoverHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		recovered, err := svc.Recover()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"recovered": recovered, "at": time.Now().UTC()})
	}
}

func failDeviceHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Kind    string `json:"kind"`
			Failing bool   `json:"failing"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		svc.SetDeviceFailing(request.Kind, request.Failing)
		writeJSON(w, http.StatusOK, map[string]any{"kind": request.Kind, "failing": request.Failing})
	}
}

func failWritebackHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Failing bool `json:"failing"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			writeError(w, http.StatusBadRequest, err)
			return
		}
		svc.SetWritebackFailing(request.Failing)
		writeJSON(w, http.StatusOK, map[string]any{"failing": request.Failing})
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}
