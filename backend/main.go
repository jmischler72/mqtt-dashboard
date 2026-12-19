package main

import (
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
	"net/http"
	"path"
	"strings"
	"time"

	"mqtt-dashboard/config"
	"mqtt-dashboard/cron"
	"mqtt-dashboard/demo"
	"mqtt-dashboard/handlers"
	"mqtt-dashboard/logic"
	"mqtt-dashboard/mcp"
	mqttclient "mqtt-dashboard/mqtt"
	"mqtt-dashboard/ws"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/httplog/v3"
)

//go:embed dist/*
var embeddedFiles embed.FS

var version = "dev"

type routerHooks struct {
	onMCPStateChange func(bool)
	onMCPServerReady func(*mcp.Server)
}

type hookedMCPStateSetter struct {
	inner    handlers.MCPStateSetter
	callback func(bool)
}

func (h hookedMCPStateSetter) SetEnabled(v bool) {
	h.inner.SetEnabled(v)
	if h.callback != nil {
		h.callback(v)
	}
}

func main() {
	runApp()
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
		isDemo           bool
		logRequests      bool
		mcpEnabled       bool
		authUsername     string
		authPassword     string
		authDuration     time.Duration
		mcpToken         string
		onMCPStateChange func(bool)
		onMCPServerReady func(*mcp.Server)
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
			for _, extra := range opts[1:] {
				if hooks, ok := extra.(routerHooks); ok {
					onMCPStateChange = hooks.onMCPStateChange
					onMCPServerReady = hooks.onMCPServerReady
				}
			}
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
	if onMCPServerReady != nil {
		onMCPServerReady(mcpServer)
	}
	var mcpSetter handlers.MCPStateSetter = mcpServer
	if onMCPStateChange != nil {
		mcpSetter = hookedMCPStateSetter{inner: mcpServer, callback: onMCPStateChange}
	}
	settingsH.SetMCPStateSetter(mcpSetter)
	settingsH.SetMCPTokenManager(mcpServer, isFixedMCPToken)
	if isDemo {
		demo.SetMCPStateSetter(mcpSetter)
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
