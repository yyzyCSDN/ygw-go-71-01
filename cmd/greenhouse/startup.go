package main

import (
	"log"
	"net/http"
	"time"

	"greenhouse/internal/service"
)

type Application struct {
	Service *service.Service
	mux     *http.ServeMux
	dataDir string
	stop    chan struct{}
}

func (a *Application) Mux() http.Handler {
	return a.mux
}

func (a *Application) Close() {
	if a.stop != nil {
		close(a.stop)
	}
	if a.Service != nil && a.dataDir != "" {
		if err := a.Service.SaveState(a.dataDir); err != nil {
			log.Printf("save state: %v", err)
		}
	}
}

func startup(cfg Config) *Application {
	svc := service.New()
	svc.Bootstrap()
	if err := svc.RestoreState(cfg.DataDir); err != nil {
		log.Printf("restore state: %v", err)
	}
	if _, err := svc.Recover(); err != nil {
		log.Printf("recover: %v", err)
	}
	application := &Application{Service: svc, mux: newMux(svc), dataDir: cfg.DataDir, stop: make(chan struct{})}
	application.startCycles()
	return application
}

func (a *Application) startCycles() {
	go a.runCycles()
}

func (a *Application) runCycles() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			if err := a.Service.ControlCycle(); err != nil {
				log.Printf("control cycle: %v", err)
			}
			if _, err := a.Service.IrrigationCycle(); err != nil {
				log.Printf("irrigation cycle: %v", err)
			}
		case <-a.stop:
			return
		}
	}
}
