package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"greenhouse/internal/service"
)

func TestHealthHandler(t *testing.T) {
	svc := service.New()
	svc.Bootstrap()
	mux := newMux(svc)
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
	if !strings.Contains(recorder.Body.String(), "ok") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}

func TestSeasonHandlerInvalid(t *testing.T) {
	svc := service.New()
	svc.Bootstrap()
	mux := newMux(svc)
	body := strings.NewReader(`{"season":"monsoon"}`)
	request := httptest.NewRequest(http.MethodPost, "/api/seasons", body)
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}
