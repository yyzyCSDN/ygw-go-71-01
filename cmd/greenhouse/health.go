package main

import (
	"net/http"

	"greenhouse/internal/service"
)

func healthHandler(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
			"season": string(svc.Climate.Season()),
			"zones":  len(svc.Climate.ZoneIDs()),
		})
	}
}
