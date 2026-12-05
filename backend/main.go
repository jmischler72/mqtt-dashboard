package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"mqtt-dashboard/config"
	"mqtt-dashboard/cron"
	"mqtt-dashboard/db"
	"mqtt-dashboard/demo"
	"mqtt-dashboard/handlers"
	"mqtt-dashboard/logic"
	"mqtt-dashboard/mcp"
	"mqtt-dashboard/ws"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httplog/v3"

	mqttclient "mqtt-dashboard/mqtt"
)

//go:embed dist/*
var embeddedFiles embed.FS

var version = "dev"

func main() {
	runtimeConfig, err := config.LoadRuntimeConfig()
	if err != nil {
		slog.Error("load runtime config", "err", err)
		os.Exit(1)
	}

	// --- Configure slog ---
	logLevel := new(slog.LevelVar)
	logLevel.Set(slog.LevelInfo)
	if lvl := runtimeConfig.LogLevel; lvl != "" {
		if err := logLevel.UnmarshalText([]byte(lvl)); err != nil {
			slog.Warn("invalid LOG_LEVEL, defaulting to info", "value", lvl)
		}
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})))

	// --- Init database ---
	if err := os.MkdirAll(runtimeConfig.DataDir, 0o750); err != nil {
		slog.Error("create data dir", "err", err)
		os.Exit(1)
	}
	database, err := db.InitDB(filepath.Join(runtimeConfig.DataDir, "mqtt-dashboard.db"))
	if err != nil {
		slog.Error("init db", "err", err)
		os.Exit(1)
	}
	defer database.Close()

	// --- Seed Brokers from Config File (if configured) ---
	config.SeedBrokersFromPath(database, runtimeConfig.SeedConfigFile)

	// --- Init broker registry ---
	registry := mqttclient.NewRegistry(database)
	registry.StartHistoryWriter()
	defer registry.StopHistoryWriter()
	initRegistrySettings(database, registry)
	mqttclient.AutoConnectFromDB(database, registry)

	// --- Init Cron scheduler ---
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		slog.Error("init scheduler", "err", err)
		os.Exit(1)
	}
	scheduler.Start()
	defer scheduler.Stop()
	cron.LoadJobsFromDB(database, scheduler)
	if err := scheduler.StartPruningJob(database); err != nil {
		slog.Error("start pruning job", "err", err)
	}

	// --- Init Logic engine ---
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
	defer logicEngine.Stop()
	logic.LoadRulesFromDB(database, logicEngine)

	// --- Init WebSocket hub ---
	wsHub := ws.NewHub(registry, database)

	// --- Optional CLI Stdio MCP Mode ---
	if len(os.Args) > 1 && (os.Args[1] == "mcp" || os.Args[1] == "--mcp-stdio") {
		mcpServer := mcp.NewServer(database, registry, scheduler, logicEngine, wsHub, version, runtimeConfig.BasePath)
		slog.Info("mcp stdio server starting", "version", version, "data_dir", runtimeConfig.DataDir)
		if err := mcpServer.ServeStdio(context.Background(), os.Stdin, os.Stdout); err != nil {
			slog.Error("mcp stdio server", "err", err)
			os.Exit(1)
		}
		return
	}

	// --- Demo Mode Auto-Reset ---
	if runtimeConfig.DemoMode {
		cronExpr := os.Getenv("MQTT_DASHBOARD_DEMO_RESET_CRON")
		if err := demo.SetupAutoReset(database, registry, scheduler, logicEngine, wsHub, runtimeConfig.SeedConfigFile, cronExpr); err != nil {
			slog.Error("setup demo auto-reset", "err", err)
		}
	}

	var frontendFS fs.FS
	if os.Getenv("APP_ENV") != "development" {
		var err error
		frontendFS, err = fs.Sub(embeddedFiles, "dist")
		if err != nil {
			slog.Error("embed dist", "err", err)
			os.Exit(1)
		}
	}

	r := buildRouter(database, registry, scheduler, logicEngine, wsHub, runtimeConfig.DataDir, frontendFS, runtimeConfig.BasePath, runtimeConfig)

	serverURL := formatServerURL(runtimeConfig.HTTPAddr, runtimeConfig.BasePath)
	printBanner(os.Stderr, version, serverURL, runtimeConfig.DataDir, runtimeConfig.DemoMode, runtimeConfig.MCPEnabled, runtimeConfig.AuthEnabled(), runtimeConfig.AuthUsername)
	slog.Info("server starting", "version", version, "url", serverURL, "addr", runtimeConfig.HTTPAddr, "data_dir", runtimeConfig.DataDir, "demo_mode", runtimeConfig.DemoMode, "mcp_enabled", runtimeConfig.MCPEnabled, "auth_enabled", runtimeConfig.AuthEnabled())
	if err := http.ListenAndServe(runtimeConfig.HTTPAddr, r); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}

func printBanner(w io.Writer, version, serverURL, dataDir string, demoMode bool, opts ...any) {
	var mcpEnabled bool
	var authEnabled bool
	var authUsername string
	if len(opts) > 0 {
		if b, ok := opts[0].(bool); ok {
			mcpEnabled = b
		}
	}
	if len(opts) > 1 {
		if b, ok := opts[1].(bool); ok {
			authEnabled = b
		}
	}
	if len(opts) > 2 {
		if s, ok := opts[2].(string); ok {
			authUsername = s
		}
	}
	tag := ""
	if demoMode {
		tag = " (demo mode)"
	}
	fmt.Fprintf(w, "\n  MQTT Dashboard v-%s%s\n", version, tag)
	fmt.Fprintf(w, "  ➜  URL:   %s\n", serverURL)
	if authEnabled {
		fmt.Fprintf(w, "  ➜  Auth:  enabled (user: %s)\n", authUsername)
	}
	if mcpEnabled {
		fmt.Fprintf(w, "  ➜  MCP:   %smcp\n", serverURL)
	}
	fmt.Fprintf(w, "  ➜  Storage: %s\n\n", dataDir)
}

func formatServerURL(addr, basePath string) string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		if strings.HasPrefix(addr, ":") {
			host = "localhost"
			port = strings.TrimPrefix(addr, ":")
		} else {
			host = "localhost"
			port = addr
		}
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	base := "/" + strings.Trim(basePath, "/")
	if base != "/" {
		base += "/"
	}
	if port == "80" {
		return fmt.Sprintf("http://%s%s", host, base)
	}
	return fmt.Sprintf("http://%s:%s%s", host, port, base)
}

func buildRouter(database *sql.DB, registry *mqttclient.BrokerRegistry, scheduler *cron.Scheduler, logicEngine logic.LogicEngine, wsHub *ws.Hub, dataDir string, frontendFS fs.FS, basePath string, opts ...any) http.Handler {
	var (
		isDemo       bool
		logRequests  bool
		mcpEnabled   bool
		authUsername string
		authPassword string
		authDuration time.Duration
		mcpToken     string
	)

	if len(opts) > 0 {
		if cfg, ok := opts[0].(config.RuntimeConfig); ok {
			isDemo = cfg.DemoMode
			logRequests = strings.EqualFold(cfg.LogLevel, "debug")
			mcpEnabled = cfg.MCPEnabled
			authUsername = cfg.AuthUsername
			authPassword = cfg.AuthPassword
			authDuration = cfg.AuthSessionDuration
			mcpToken = cfg.EffectiveMCPToken()
		} else {
			if b, ok := opts[0].(bool); ok {
				isDemo = b
			}
			if len(opts) > 1 {
				if b, ok := opts[1].(bool); ok {
					logRequests = b
				}
			}
			if len(opts) > 2 {
				if b, ok := opts[2].(bool); ok {
					mcpEnabled = b
				}
			}
		}
	}

	// --- Init handlers ---
	brokerH := handlers.NewBrokerHandler(database, registry)
	layoutH := handlers.NewLayoutHandler(database, scheduler)
	layoutH.SetInvalidator(wsHub)
	layoutH.SetLogicEngine(logicEngine)
	publishH := handlers.NewPublishHandler(database, registry)
	cronH := handlers.NewCronHandler(database, scheduler)
	logicH := handlers.NewLogicHandler(database, logicEngine)
	automationsH := handlers.NewAutomationsHandler(
		database,
		handlers.NewCronAutomationProvider(database, scheduler),
		handlers.NewLogicAutomationProvider(database, logicEngine),
	)
	dashboardH := handlers.NewDashboardHandler(database, scheduler)
	dashboardH.SetInvalidator(wsHub)
	dashboardH.SetLogicEngine(logicEngine)
	settingsH := handlers.NewSettingsHandler(database, registry)
	explorerH := handlers.NewExplorerHandler(database)
	imageH := handlers.NewImageHandler(dataDir)

	// --- Router ---
	app := chi.NewRouter()
	httpLogLevel := slog.LevelError
	if logRequests {
		httpLogLevel = slog.LevelDebug
	}
	statusEndpoint := strings.TrimSuffix(basePath, "/") + "/api/brokers/status"
	app.Use(httplog.RequestLogger(slog.Default(), &httplog.Options{
		Level:         httpLogLevel,
		RecoverPanics: true,
		Skip: func(req *http.Request, respStatus int) bool {
			return req.URL.Path == statusEndpoint
		},
	}))
	app.Use(corsMiddleware)

	// Check DB setting for mcp_enabled, with runtimeConfig override taking precedence
	var dbMcpEnabled bool
	_ = database.QueryRow(`SELECT COALESCE(mcp_enabled, 0) FROM app_settings WHERE id = 1`).Scan(&dbMcpEnabled)

	isMCPActive := dbMcpEnabled || mcpEnabled
	if mcpEnabled && !dbMcpEnabled {
		_, _ = database.Exec(`UPDATE app_settings SET mcp_enabled = 1 WHERE id = 1`)
		isMCPActive = true
	}

	// Ensure an MCP token exists in DB if none exists
	var dbMcpToken string
	_ = database.QueryRow(`SELECT COALESCE(mcp_token, '') FROM app_settings WHERE id = 1`).Scan(&dbMcpToken)
	if dbMcpToken == "" {
		tokenBytes := make([]byte, 24)
		if _, err := rand.Read(tokenBytes); err == nil {
			dbMcpToken = "mcp_" + hex.EncodeToString(tokenBytes)
			_, _ = database.Exec(`UPDATE app_settings SET mcp_token = ? WHERE id = 1`, dbMcpToken)
		}
	}

	isFixedMCPToken := mcpToken != ""
	if mcpToken == "" {
		mcpToken = dbMcpToken
	}

	mcpServer := mcp.NewServer(database, registry, scheduler, logicEngine, wsHub, version, basePath)
	mcpServer.SetEnabled(isMCPActive)
	if mcpToken != "" {
		mcpServer.SetToken(mcpToken)
	}
	mcpServer.MountRoutes(app)
	settingsH.SetMCPStateSetter(mcpServer)
	settingsH.SetMCPTokenManager(mcpServer, isFixedMCPToken)
	if isDemo {
		demo.SetMCPStateSetter(mcpServer)
	}

	authH := handlers.NewAuthHandler(database, authUsername, authPassword, authDuration, authPassword != "", basePath)

	// Public Auth endpoints
	app.Post("/api/auth/login", authH.Login)
	app.Post("/api/auth/logout", authH.Logout)
	app.Get("/api/auth/status", authH.Status)

	// Health (public)
	app.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"status":       "ok",
			"version":      version,
			"demo_mode":    isDemo,
			"mcp_enabled":  mcpServer.IsEnabled(),
			"auth_enabled": authPassword != "",
		})
	})

	// Runtime config (public)
	app.Get("/api/config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"demo_mode":    isDemo,
			"mcp_enabled":  mcpServer.IsEnabled(),
			"auth_enabled": authPassword != "",
		})
	})

	// Protected endpoints (require auth when authPassword is set)
	authMiddleware := handlers.RequireAuth(database, authPassword != "")
	app.Group(func(protected chi.Router) {
		protected.Use(authMiddleware)

		// Brokers
		protected.Get("/api/brokers", brokerH.ListBrokers)
		protected.Post("/api/brokers", brokerH.CreateBroker)
		protected.Get("/api/brokers/status", brokerH.GetBrokersStatus)
		protected.Put("/api/brokers/reorder", brokerH.ReorderBrokers)
		protected.Get("/api/brokers/{id}/info", brokerH.GetBrokerInfo)
		protected.Put("/api/brokers/{id}", brokerH.UpdateBroker)
		protected.Delete("/api/brokers/{id}", brokerH.DeleteBroker)

		// Layouts
		protected.Get("/api/layouts", layoutH.GetLayouts)
		protected.Post("/api/layouts", layoutH.CreatePanel)
		protected.Put("/api/layouts/batch", layoutH.BatchUpdatePositions)
		protected.Post("/api/layouts/{id}/duplicate", layoutH.DuplicatePanel)
		protected.Post("/api/layouts/{id}/move", layoutH.MovePanel)
		protected.Post("/api/layouts/{id}/copy-to", layoutH.CopyPanelTo)
		protected.Put("/api/layouts/{id}", layoutH.UpdatePanel)
		protected.Delete("/api/layouts/{id}", layoutH.DeletePanel)

		// Dashboards
		protected.Get("/api/dashboards", dashboardH.ListDashboards)
		protected.Post("/api/dashboards", dashboardH.CreateDashboard)
		protected.Post("/api/dashboards/import", dashboardH.ImportDashboard)
		protected.Put("/api/dashboards/{id}", dashboardH.RenameDashboard)
		protected.Delete("/api/dashboards/{id}", dashboardH.DeleteDashboard)

		// Publish
		protected.Post("/api/publish", publishH.Publish)

		// Automations (generalized)
		protected.Get("/api/automations", automationsH.ListAutomations)
		protected.Put("/api/automations/{panelId}/toggle", automationsH.ToggleAutomation)

		// Cron
		protected.Post("/api/cron/{panelId}", cronH.UpsertCron)
		protected.Delete("/api/cron/{panelId}", cronH.DeleteCron)
		protected.Put("/api/cron/{panelId}/toggle", cronH.ToggleCron)
		protected.Get("/api/cron/{panelId}", cronH.GetCronStatus)

		// Logic
		protected.Post("/api/logic/{panelId}", logicH.UpsertLogic)
		protected.Delete("/api/logic/{panelId}", logicH.DeleteLogic)
		protected.Put("/api/logic/{panelId}/toggle", logicH.ToggleLogic)
		protected.Get("/api/logic/{panelId}", logicH.GetLogicStatus)

		// Settings
		protected.Get("/api/settings", settingsH.GetSettings)
		protected.Put("/api/settings", settingsH.UpdateSettings)
		protected.Patch("/api/settings", settingsH.PatchSettings)
		protected.Post("/api/settings/mcp-token/regenerate", settingsH.RegenerateMCPToken)

		// History
		protected.Get("/api/history/size", settingsH.GetHistorySize)
		protected.Delete("/api/history", settingsH.ClearHistory)

		// Images (visual panels)
		protected.Post("/api/images", imageH.UploadImage)
		protected.Get("/api/images/presets", imageH.ListPresets)
		protected.Get("/api/images/{filename}", imageH.ServeImage)
		protected.Delete("/api/images/{filename}", imageH.DeleteImage)

		// Explorer
		protected.Get("/api/explorer/tree", explorerH.GetTree)
		protected.Get("/api/explorer/history", explorerH.GetHistory)
		protected.Get("/api/explorer/activity", explorerH.GetActivity)

		// WebSocket
		protected.Get("/ws", wsHub.ServeWS)
	})

	// Static frontend (production only)
	if frontendFS != nil {
		app.Handle("/*", spaHandler(frontendFS, http.FileServer(http.FS(frontendFS)), basePath))
	}

	if basePath == "/" {
		return app
	}
	r := chi.NewRouter()
	r.Mount(strings.TrimSuffix(basePath, "/"), app)
	return r
}

// initRegistrySettings reads app_settings from the DB and applies them to the registry.
func initRegistrySettings(database *sql.DB, registry *mqttclient.BrokerRegistry) {
	var saveSys bool
	row := database.QueryRow(`SELECT COALESCE(save_sys_topics, 0) FROM app_settings WHERE id = 1`)
	if err := row.Scan(&saveSys); err != nil {
		saveSys = false
	}
	registry.SetSaveSysTopics(saveSys)
}



// spaHandler wraps a file server to serve index.html for unknown paths (client-side routing).
func spaHandler(distFS fs.FS, h http.Handler, basePath string) http.Handler {
	indexHTML, indexErr := precomputeIndexHTML(distFS, basePath)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.NotFound(w, r)
			return
		}
		requestPath := r.URL.Path
		if basePath != "/" {
			requestPath = strings.TrimPrefix(requestPath, strings.TrimSuffix(basePath, "/"))
		}
		cleanPath := path.Clean("/" + requestPath)
		trimmed := strings.TrimPrefix(cleanPath, "/")
		if trimmed == "api" || strings.HasPrefix(trimmed, "api/") || trimmed == "mcp" || strings.HasPrefix(trimmed, "mcp/") {
			http.NotFound(w, r)
			return
		}
		path := trimmed
		if path == "" {
			path = "index.html"
		}
		stat, err := fs.Stat(distFS, path)
		if err != nil || stat.IsDir() || path == "index.html" {
			serveIndex(w, indexHTML, indexErr)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = "/" + path
		h.ServeHTTP(w, r2)
	})
}

// precomputeIndexHTML reads and injects the document base into index.html once at startup.
func precomputeIndexHTML(distFS fs.FS, basePath string) ([]byte, error) {
	data, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		return nil, errors.New("frontend index not found")
	}
	const marker = "</head>"
	if !strings.Contains(string(data), marker) {
		return nil, errors.New("frontend index is invalid")
	}
	base := `<base href="` + basePath + `">`
	return []byte(strings.Replace(string(data), marker, base+marker, 1)), nil
}

// serveIndex writes the precomputed index.html. The production frontend
// is built with relative asset URLs, so one embedded binary can be mounted at
// either / or a validated sub-path without a separate frontend build.
func serveIndex(w http.ResponseWriter, indexHTML []byte, err error) {
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(indexHTML)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With, Mcp-Session-Id")
		w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
