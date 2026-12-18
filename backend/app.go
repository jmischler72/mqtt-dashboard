package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"sync"

	"mqtt-dashboard/config"
	"mqtt-dashboard/cron"
	"mqtt-dashboard/db"
	"mqtt-dashboard/demo"
	"mqtt-dashboard/logic"
	"mqtt-dashboard/mcp"
	mqttclient "mqtt-dashboard/mqtt"
	"mqtt-dashboard/ws"
)

// AppCore owns the shared backend services (SQLite, MQTT broker registry,
// cron scheduler, logic engine, WebSocket/stream hub, and Chi HTTP router)
// used by both the standalone server and Wails desktop modes.
type AppCore struct {
	cfg         config.RuntimeConfig
	db          *sql.DB
	registry    *mqttclient.BrokerRegistry
	scheduler   *cron.Scheduler
	logicEngine *logic.Engine
	wsHub       *ws.Hub
	mcpServer   *mcp.Server
	loopbackMCP *LoopbackMCPServer
	loopbackMu  sync.Mutex
	handler     http.Handler
	version     string
	closeOnce   sync.Once
}

func configureLogging(level string) {
	logLevel := new(slog.LevelVar)
	logLevel.Set(slog.LevelInfo)
	if level != "" {
		if err := logLevel.UnmarshalText([]byte(level)); err != nil {
			slog.Warn("invalid LOG_LEVEL, defaulting to info", "value", level)
		}
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})))
}

func loadEmbeddedFrontend() (fs.FS, error) {
	if os.Getenv("APP_ENV") == "development" {
		return nil, nil
	}
	return fs.Sub(embeddedFiles, "dist")
}

// NewAppCore initializes storage, MQTT clients, automations, the real-time hub,
// and the HTTP router. Call Close() on exit to flush history and close SQLite.
func NewAppCore(cfg config.RuntimeConfig, frontendFS fs.FS, ver string) (*AppCore, error) {
	if err := os.MkdirAll(cfg.DataDir, 0o750); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	database, err := db.InitDB(filepath.Join(cfg.DataDir, "mqtt-dashboard.db"))
	if err != nil {
		return nil, fmt.Errorf("init db: %w", err)
	}

	config.SeedBrokersFromPath(database, cfg.SeedConfigFile)

	registry := mqttclient.NewRegistry(database)
	registry.StartHistoryWriter()
	initRegistrySettings(database, registry)
	mqttclient.AutoConnectFromDB(database, registry)

	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		registry.RemoveAllBrokers()
		registry.StopHistoryWriter()
		_ = database.Close()
		return nil, fmt.Errorf("init scheduler: %w", err)
	}
	scheduler.Start()
	cron.LoadJobsFromDB(database, scheduler)
	if err := scheduler.StartPruningJob(database); err != nil {
		slog.Error("start pruning job", "err", err)
	}

	logicEngine := logic.NewEngine(registry, logic.WithOnTrip(func(panelID string) {
		row := database.QueryRow(`SELECT COALESCE(config_json, '{}') FROM dashboard_layouts WHERE id = ?`, panelID)
		var cfgStr string
		if err := row.Scan(&cfgStr); err == nil {
			var cfgMap map[string]any
			if err := json.Unmarshal([]byte(cfgStr), &cfgMap); err == nil && cfgMap != nil {
				cfgMap["enabled"] = false
				if b, err := json.Marshal(cfgMap); err == nil {
					_, _ = database.Exec(`UPDATE dashboard_layouts SET config_json = ? WHERE id = ?`, string(b), panelID)
				}
			}
		}
	}))
	logic.LoadRulesFromDB(database, logicEngine)

	wsHub := ws.NewHub(registry, database)

	if cfg.DemoMode {
		cronExpr := os.Getenv("MQTT_DASHBOARD_DEMO_RESET_CRON")
		if err := demo.SetupAutoReset(database, registry, scheduler, logicEngine, wsHub, cfg.SeedConfigFile, cronExpr); err != nil {
			slog.Error("setup demo auto-reset", "err", err)
		}
	}

	core := &AppCore{
		cfg:         cfg,
		db:          database,
		registry:    registry,
		scheduler:   scheduler,
		logicEngine: logicEngine,
		wsHub:       wsHub,
		version:     ver,
	}

	hooks := routerHooks{
		onMCPServerReady: func(srv *mcp.Server) {
			core.mcpServer = srv
		},
		onMCPStateChange: func(enabled bool) {
			core.syncLoopbackMCP(enabled)
		},
	}
	core.handler = buildRouter(database, registry, scheduler, logicEngine, wsHub, cfg.DataDir, frontendFS, cfg.BasePath, cfg, hooks)

	return core, nil
}

// EnableLoopbackMCP activates on-demand localhost-only HTTP MCP hosting for
// desktop mode: the 127.0.0.1 listener starts when MCP is enabled and stops
// immediately when disabled.
func (a *AppCore) EnableLoopbackMCP() {
	if a.mcpServer == nil {
		return
	}
	a.loopbackMu.Lock()
	if a.loopbackMCP == nil {
		a.loopbackMCP = NewLoopbackMCPServer(a.cfg.HTTPAddr, a.mcpServer)
	}
	enabled := a.mcpServer.IsEnabled()
	a.loopbackMu.Unlock()

	a.syncLoopbackMCP(enabled)
}

func (a *AppCore) syncLoopbackMCP(enabled bool) {
	a.loopbackMu.Lock()
	lb := a.loopbackMCP
	a.loopbackMu.Unlock()
	if lb == nil {
		return
	}
	if enabled {
		if err := lb.Start(); err != nil {
			slog.Error("start desktop loopback MCP server", "err", err)
		}
	} else {
		lb.Stop()
	}
}

// LoopbackMCPURL returns the active (or preferred) desktop loopback MCP URL.
func (a *AppCore) LoopbackMCPURL() string {
	a.loopbackMu.Lock()
	lb := a.loopbackMCP
	a.loopbackMu.Unlock()
	if lb == nil {
		return ""
	}
	return lb.URL()
}

// LoopbackMCPRunning reports whether the desktop loopback MCP server is listening.
func (a *AppCore) LoopbackMCPRunning() bool {
	a.loopbackMu.Lock()
	lb := a.loopbackMCP
	a.loopbackMu.Unlock()
	if lb == nil {
		return false
	}
	return lb.Running()
}

// Handler returns the configured HTTP router (API + embedded SPA).
func (a *AppCore) Handler() http.Handler {
	return a.handler
}

// WSHub returns the real-time MQTT hub.
func (a *AppCore) WSHub() *ws.Hub {
	return a.wsHub
}

// Config returns the active runtime configuration.
func (a *AppCore) Config() config.RuntimeConfig {
	return a.cfg
}

// ServeMCPStdio runs the MCP server over stdio until EOF or context cancellation.
func (a *AppCore) ServeMCPStdio(ctx context.Context) error {
	mcpServer := mcp.NewServer(a.db, a.registry, a.scheduler, a.logicEngine, a.wsHub, a.version, a.cfg.BasePath)
	slog.Info("mcp stdio server starting", "version", a.version, "data_dir", a.cfg.DataDir)
	return mcpServer.ServeStdio(ctx, os.Stdin, os.Stdout)
}

// Close cleanly shuts down all background goroutines, brokers, and SQLite.
func (a *AppCore) Close() {
	a.closeOnce.Do(func() {
		a.loopbackMu.Lock()
		lb := a.loopbackMCP
		a.loopbackMu.Unlock()
		if lb != nil {
			lb.Stop()
		}
		if a.logicEngine != nil {
			a.logicEngine.Stop()
		}
		if a.scheduler != nil {
			a.scheduler.Stop()
		}
		if a.wsHub != nil {
			a.wsHub.CloseAllClients()
		}
		if a.registry != nil {
			a.registry.RemoveAllBrokers()
			a.registry.StopHistoryWriter()
		}
		if a.db != nil {
			_ = a.db.Close()
		}
	})
}

func runHTTPServer(core *AppCore) error {
	cfg := core.Config()
	serverURL := formatServerURL(cfg.HTTPAddr, cfg.BasePath)
	printBanner(os.Stderr, core.version, serverURL, cfg.DataDir, cfg.DemoMode, cfg.MCPEnabled, cfg.AuthEnabled(), cfg.AuthUsername)
	slog.Info("server starting", "version", core.version, "url", serverURL, "addr", cfg.HTTPAddr, "data_dir", cfg.DataDir, "demo_mode", cfg.DemoMode, "mcp_enabled", cfg.MCPEnabled, "auth_enabled", cfg.AuthEnabled())
	return http.ListenAndServe(cfg.HTTPAddr, core.Handler())
}
