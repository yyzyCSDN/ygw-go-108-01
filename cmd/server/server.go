package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shipengine/internal/alarm"
	"shipengine/internal/auxp"
	"shipengine/internal/console"
	"shipengine/internal/engine"
	"shipengine/internal/event"
	"shipengine/internal/lube"
	"shipengine/internal/record"
	"shipengine/internal/safety"
)

type App struct {
	cfg     Config
	bus     *event.Bus
	eng     *engine.Manager
	alm     *alarm.Manager
	rec     *record.Recorder
	saf     *safety.Manager
	auxm    *auxp.Manager
	mon     *lube.Monitor
	con     *console.Console
	server  *http.Server
	stopCh  chan os.Signal
}

func NewApp(cfg Config) (*App, error) {
	bus := event.NewBus()
	rec, err := record.NewRecorder(cfg.Dir, bus)
	if err != nil {
		return nil, err
	}
	if _, err := rec.Replay(); err != nil {
		return nil, err
	}
	eng := engine.NewManager(engine.SimActuator{}, bus)
	alm := alarm.NewManager()
	saf := safety.NewManager(bus)
	auxm := auxp.NewManager()
	disp := alarm.NewDispatcher(bus, rec)
	alm.SetDispatcher(disp)
	mon := lube.NewMonitor(eng, saf, alm, rec, bus, auxm, lube.WithConfirmTimeout(cfg.ConfirmTimeout))
	for _, id := range []string{"ME1", "ME2"} {
		if err := mon.Register(id); err != nil {
			return nil, err
		}
	}
	for _, id := range []string{"GE1", "GE2"} {
		auxm.Register(id)
	}
	auxm.UpdateLoad("GE1", 0.82)
	auxm.UpdateLoad("GE2", 0.71)
	if err := mon.Recover(); err != nil {
		return nil, err
	}
	con := console.NewConsole(mon, bus)
	return &App{
		cfg:    cfg,
		bus:    bus,
		eng:    eng,
		alm:    alm,
		rec:    rec,
		saf:    saf,
		auxm:   auxm,
		mon:    mon,
		con:    con,
		stopCh: make(chan os.Signal, 1),
	}, nil
}

func (a *App) Run() error {
	mux := a.routes()
	a.server = &http.Server{
		Addr:              a.cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	signal.Notify(a.stopCh, os.Interrupt, syscall.SIGTERM)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go a.serviceLoop(ctx)
	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-a.stopCh:
		cancel()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer shutdownCancel()
		_ = a.server.Shutdown(shutdownCtx)
		_ = a.rec.Close()
		return nil
	}
}

func (a *App) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/healthz", a.handleHealth)
	mux.HandleFunc("/api/summary", a.handleSummary)
	mux.HandleFunc("/api/events", a.handleEvents)
	mux.HandleFunc("/api/version", a.handleVersion)
	mux.HandleFunc("/api/telemetry", a.handleTelemetry)
	mux.HandleFunc("/api/console/start", a.commandHandler("start"))
	mux.HandleFunc("/api/console/stop", a.commandHandler("stop"))
	mux.HandleFunc("/api/console/reset", a.commandHandler("reset"))
	mux.HandleFunc("/api/console/local", a.commandHandler("local"))
	mux.HandleFunc("/api/console/auto", a.commandHandler("auto"))
	return mux
}

func (a *App) serviceLoop(ctx context.Context) {
	ticker := time.NewTicker(a.cfg.TickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			a.mon.GoTick()
			a.mon.StopProgressTick()
			a.mon.MonitorTick()
		}
	}
}
