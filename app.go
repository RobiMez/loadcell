package main

import (
	"context"
	"errors"

	"loadcell/engine"
	"loadcell/importers"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App is the Wails-bound surface for the frontend.
type App struct {
	ctx      context.Context
	engine   *engine.Engine
	requests *requestStore
	runs     *runStore
	flows    *flowStore
	sample   *sampleCache
}

// NewApp creates a new App application struct.
func NewApp() *App {
	return &App{
		engine:   engine.New(),
		requests: newRequestStore(),
		runs:     newRunStore(),
		flows:    newFlowStore(),
		sample:   newSampleCache(),
	}
}

// startup is called when the app starts. The context is saved so we can call
// the Wails runtime methods.
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// StartTest validates cfg, starts the engine, and wires live metrics to a
// Wails event named "metrics". Returns an error if cfg is invalid or a test
// is already running.
func (a *App) StartTest(cfg engine.Config) error {
	if a.ctx == nil {
		return errors.New("app not started")
	}
	a.engine.OnMetrics(func(m engine.Metrics) {
		runtime.EventsEmit(a.ctx, "metrics", m)
	})
	return a.engine.Start(cfg)
}

// StopTest cancels a running test. No-op if nothing is running.
func (a *App) StopTest() {
	a.engine.Stop()
}

// ListRequests returns saved request templates, newest first.
func (a *App) ListRequests() ([]SavedRequest, error) {
	return a.requests.List()
}

// SaveRequest creates (when ID is empty) or updates the given request, and
// returns the persisted version with timestamps and ID populated.
func (a *App) SaveRequest(req SavedRequest) (SavedRequest, error) {
	return a.requests.Upsert(req)
}

// DeleteRequest removes a saved request by ID. Missing ID is not an error.
func (a *App) DeleteRequest(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return a.requests.Delete(id)
}

// ListRuns returns persisted load-test runs, newest first.
func (a *App) ListRuns() ([]SavedRun, error) {
	return a.runs.List()
}

// SaveRun persists a completed run and returns it with id/startedAt filled.
func (a *App) SaveRun(r SavedRun) (SavedRun, error) {
	return a.runs.Save(r)
}

// ImportRun parses load-test results produced by an external tool (k6,
// vegeta, ...), persists the resulting run, and returns it. name is used as a
// fallback display name (typically the source filename). The format is
// auto-detected from contents.
func (a *App) ImportRun(name string, contents string) (SavedRun, error) {
	run, err := importers.ImportRun(name, []byte(contents))
	if err != nil {
		return SavedRun{}, err
	}
	return a.runs.Save(run)
}

// DeleteRun removes a persisted run by ID.
func (a *App) DeleteRun(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return a.runs.Delete(id)
}

// ListFlows returns saved flows newest-first.
func (a *App) ListFlows() ([]SavedFlow, error) {
	return a.flows.List()
}

// SaveFlow creates (when ID is empty) or updates the given flow, and
// returns the persisted version with timestamps and ID populated.
func (a *App) SaveFlow(f SavedFlow) (SavedFlow, error) {
	return a.flows.Upsert(f)
}

// ImportSwagger parses an OpenAPI 2.0 (Swagger) or 3.0 spec in JSON or YAML
// format and returns unsaved SavedRequest templates — one per path+method
// combination. IDs are empty; the frontend saves the user-selected subset via
// SaveRequest.
func (a *App) ImportSwagger(contents string) ([]SavedRequest, error) {
	return ParseSwagger(contents)
}

// DeleteFlow removes a saved flow by ID.
func (a *App) DeleteFlow(id string) error {
	if id == "" {
		return errors.New("id is required")
	}
	return a.flows.Delete(id)
}
