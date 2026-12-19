package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"mqtt-dashboard/config"
	"mqtt-dashboard/cron"
	"mqtt-dashboard/db"
	"mqtt-dashboard/handlers"
	"mqtt-dashboard/logic"
	mqttclient "mqtt-dashboard/mqtt"
	"mqtt-dashboard/ws"
)

func TestCorsMiddleware_SetsHeaders(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want '*'", got)
	}
	methods := rec.Header().Get("Access-Control-Allow-Methods")
	if !strings.Contains(methods, "PATCH") {
		t.Errorf("Access-Control-Allow-Methods %q does not contain PATCH", methods)
	}
}

func TestCorsMiddleware_PreflightReturns204(t *testing.T) {
	handler := corsMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called for OPTIONS preflight")
	}))

	req := httptest.NewRequest(http.MethodOptions, "/api/brokers", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("OPTIONS status = %d, want 204", rec.Code)
	}
}


func TestSpaHandler_DelegatesToFileServer(t *testing.T) {
	called := false
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	// A missing path falls back to index.html and does not bypass the runtime
	// base-tag injection.
	emptyFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}
	h := spaHandler(emptyFS, inner, "/")
	req := httptest.NewRequest(http.MethodGet, "/some/path", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if called {
		t.Error("spaHandler fallback should serve index directly")
	}
	if rec.Code != http.StatusOK {
		t.Errorf("spaHandler fallback status = %d, want 200", rec.Code)
	}
}

func TestSpaHandler_ServesExistingFile(t *testing.T) {
	var passedPath string
	inner := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		passedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	})

	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
		"app.js":     &fstest.MapFile{Data: []byte("console.log('hi')")},
	}

	h := spaHandler(testFS, inner, "/")

	// Test existing app.js
	req := httptest.NewRequest(http.MethodGet, "/app.js", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if passedPath != "/app.js" {
		t.Errorf("spaHandler existing file path = %q, want '/app.js'", passedPath)
	}

	// Root maps to index.html, which is served directly so the handler can add
	// the document base at runtime.
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("spaHandler root status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `<base href="/">`) {
		t.Errorf("spaHandler root did not inject base tag: %q", rec.Body.String())
	}
}

func TestInitRegistrySettings(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	registry := mqttclient.NewRegistry(database)

	// Default setting is save_sys_topics = 0 (false)
	initRegistrySettings(database, registry)

	// Update to 1 (true)
	if _, err := database.Exec(`UPDATE app_settings SET save_sys_topics = 1 WHERE id = 1`); err != nil {
		t.Fatalf("update app_settings: %v", err)
	}
	initRegistrySettings(database, registry)

	// Test with closed db (error fallback)
	dbClosed, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	dbClosed.Close()
	initRegistrySettings(dbClosed, registry)
}

func TestAutoConnectFromDB(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	registry := mqttclient.NewRegistry(database)

	// Insert enabled and disabled brokers (use invalid ca_cert so TLS parsing fails immediately without network timeout)
	_, err = database.Exec(`
		INSERT INTO mqtt_brokers (id, name, host, port, client_id, is_enabled, sort_order, tls_enabled, ca_cert)
		VALUES 
			('b1', 'Broker 1', 'localhost', 1883, 'c1', 1, 1, 1, 'invalid-ca'),
			('b2', 'Broker 2', '127.0.0.1', 1884, 'c2', 1, 2, 1, 'invalid-ca'),
			('b3', 'Broker 3', 'localhost', 1885, 'c3', 0, 3, 0, '')
	`)
	if err != nil {
		t.Fatalf("insert brokers: %v", err)
	}

	mqttclient.AutoConnectFromDB(database, registry)

	if registry.DefaultBrokerID() != "b1" {
		t.Errorf("DefaultBrokerID = %q, want 'b1'", registry.DefaultBrokerID())
	}

	// Test with closed DB
	dbClosed, _ := db.InitDB(":memory:")
	dbClosed.Close()
	mqttclient.AutoConnectFromDB(dbClosed, registry)
}

func TestLoadCronJobsFromDB(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}

	// Insert various layouts: valid cron, invalid json, empty cron_expr, non-cron panel
	_, err = database.Exec(`
		INSERT INTO dashboard_layouts (id, dashboard_id, title, panel_type, config_json, broker_id)
		VALUES 
			('p1', 'default', 'Cron 1', 'cron', '{"cron_expr":"*/5 * * * *","topic":"test","payload":"hi","qos":0,"retain":false,"enabled":true}', 'b1'),
			('p2', 'default', 'Cron Bad JSON', 'cron', 'invalid json', 'b1'),
			('p3', 'default', 'Cron Empty Expr', 'cron', '{"cron_expr":""}', 'b1'),
			('p4', 'default', 'Button Panel', 'button', '{}', 'b1')
	`)
	if err != nil {
		t.Fatalf("insert layouts: %v", err)
	}

	cron.LoadJobsFromDB(database, scheduler)

	if _, ok := scheduler.GetJob("p1"); !ok {
		t.Error("expected job p1 to be loaded")
	}
	if _, ok := scheduler.GetJob("p2"); ok {
		t.Error("expected job p2 not to be loaded")
	}

	// Test with closed DB
	dbClosed, _ := db.InitDB(":memory:")
	dbClosed.Close()
	cron.LoadJobsFromDB(dbClosed, scheduler)
}

func TestLoadLogicRulesFromDB(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	registry := mqttclient.NewRegistry(database)
	engine := logic.NewEngine(registry)
	defer engine.Stop()

	// Insert various layouts: valid logic, invalid json, empty topics, non-logic panel
	_, err = database.Exec(`
		INSERT INTO dashboard_layouts (id, dashboard_id, title, panel_type, config_json, broker_id)
		VALUES 
			('p1', 'default', 'Logic 1', 'logic', '{"source_topic":"sensors/temp","target_topic":"fan/set","payload":"ON","enabled":true}', 'b1'),
			('p2', 'default', 'Logic Bad JSON', 'logic', 'invalid json', 'b1'),
			('p3', 'default', 'Logic Empty Source', 'logic', '{"source_topic":""}', 'b1'),
			('p4', 'default', 'Button Panel', 'button', '{}', 'b1')
	`)
	if err != nil {
		t.Fatalf("insert layouts: %v", err)
	}

	logic.LoadRulesFromDB(database, engine)

	if _, ok := engine.GetRule("p1"); !ok {
		t.Error("expected rule p1 to be loaded")
	}
	if _, ok := engine.GetRule("p2"); ok {
		t.Error("expected rule p2 not to be loaded")
	}

	// Test with closed DB
	dbClosed, _ := db.InitDB(":memory:")
	dbClosed.Close()
	logic.LoadRulesFromDB(dbClosed, engine)
}

func TestBuildRouter(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()

	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()
	wsHub := ws.NewHub(registry, database)
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head>app</html>")},
	}

	router := buildRouter(database, registry, scheduler, logicEngine, wsHub, t.TempDir(), testFS, "/")

	// Health check
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("health status = %d, want 200", rec.Code)
	}

	// Static fallback
	req = httptest.NewRequest(http.MethodGet, "/unknown-page", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("static fallback status = %d, want 200", rec.Code)
	}
}

func TestBuildRouter_MountsBasePath(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()
	router := buildRouter(database, registry, scheduler, logicEngine, ws.NewHub(registry, database), t.TempDir(), fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<html><head></head><body>app</body></html>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('app')")},
	}, "/mqtt-dashboard/")

	for _, requestPath := range []string{"/mqtt-dashboard/api/health", "/mqtt-dashboard/dashboard"} {
		req := httptest.NewRequest(http.MethodGet, requestPath, nil)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("%s status = %d, want 200", requestPath, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/mqtt-dashboard/dashboard", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `<base href="/mqtt-dashboard/">`) {
		t.Errorf("prefixed SPA page did not inject base tag: %q", rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Errorf("unprefixed health status = %d, want 404", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/mqtt-dashboard/assets/app.js", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("prefixed asset status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "console.log('app')" {
		t.Errorf("prefixed asset body = %q, want JavaScript asset", rec.Body.String())
	}
}

func TestSpaHandler_RejectsNonGetHeadMethods(t *testing.T) {
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}
	h := spaHandler(testFS, http.NotFoundHandler(), "/")

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
		req := httptest.NewRequest(method, "/some/path", nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s /some/path status = %d, want 404", method, rec.Code)
		}
	}
}

func TestSpaHandler_RejectsApiPaths(t *testing.T) {
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}
	hRoot := spaHandler(testFS, http.NotFoundHandler(), "/")
	for _, p := range []string{"/api", "/api/", "/api/typo", "/api/publish", "//api", "//api/", "//api/typo"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		hRoot.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s status = %d, want 404", p, rec.Code)
		}
	}

	hSub := spaHandler(testFS, http.NotFoundHandler(), "/mqtt-dashboard/")
	for _, p := range []string{"/mqtt-dashboard/api", "/mqtt-dashboard/api/", "/mqtt-dashboard/api/typo", "/mqtt-dashboard//api", "/mqtt-dashboard//api/typo"} {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		rec := httptest.NewRecorder()
		hSub.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s under subpath status = %d, want 404", p, rec.Code)
		}
	}
}

func TestSpaHandler_ConsecutiveSlashesServeStaticAsset(t *testing.T) {
	testFS := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<html><head></head>index</html>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('hi')")},
	}
	h := spaHandler(testFS, http.FileServer(http.FS(testFS)), "/")
	req := httptest.NewRequest(http.MethodGet, "//assets/app.js", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("//assets/app.js status = %d, want 200", rec.Code)
	}
	if rec.Body.String() != "console.log('hi')" {
		t.Errorf("//assets/app.js body = %q, want static asset", rec.Body.String())
	}
}

func TestSpaHandler_DirectoryFallback(t *testing.T) {
	fileServerCalled := false
	dummyServer := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fileServerCalled = true
		w.WriteHeader(http.StatusMovedPermanently)
	})

	testFS := fstest.MapFS{
		"index.html":    &fstest.MapFile{Data: []byte("<html><head></head>index</html>")},
		"assets/app.js": &fstest.MapFile{Data: []byte("console.log('hi')")},
	}

	h := spaHandler(testFS, dummyServer, "/")
	req := httptest.NewRequest(http.MethodGet, "/assets", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if fileServerCalled {
		t.Error("spaHandler should not delegate directory path to file server")
	}
	if rec.Code != http.StatusOK {
		t.Errorf("directory fallback status = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "index") {
		t.Errorf("directory fallback body = %q, want index.html content", rec.Body.String())
	}
}

func TestSpaHandler_HeadMethod(t *testing.T) {
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}
	h := spaHandler(testFS, http.NotFoundHandler(), "/")
	req := httptest.NewRequest(http.MethodHead, "/dashboard", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("HEAD /dashboard status = %d, want 200", rec.Code)
	}
}

func TestBuildRouter_SkipLoggerForStatusUnderBasePath(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()
	router := buildRouter(database, registry, scheduler, logicEngine, ws.NewHub(registry, database), t.TempDir(), fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}, "/mqtt-dashboard/")

	req := httptest.NewRequest(http.MethodGet, "/mqtt-dashboard/api/brokers/status", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status endpoint under base_path status = %d, want 200", rec.Code)
	}
}


func TestBuildRouter_DemoMode(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}

	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()
	router := buildRouter(database, registry, scheduler, logicEngine, ws.NewHub(registry, database), t.TempDir(), fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}, "/", true)

	// Health check with demo_mode
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("health status = %d, want 200", rec.Code)
	}
	var healthResp struct {
		Status   string `json:"status"`
		DemoMode bool   `json:"demo_mode"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&healthResp); err != nil {
		t.Fatalf("decode health resp: %v", err)
	}
	if healthResp.Status != "ok" || !healthResp.DemoMode {
		t.Fatalf("unexpected health response: %+v", healthResp)
	}

	// Runtime config endpoint
	req = httptest.NewRequest(http.MethodGet, "/api/config", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("config status = %d, want 200", rec.Code)
	}
	var configResp struct {
		DemoMode bool `json:"demo_mode"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&configResp); err != nil {
		t.Fatalf("decode config resp: %v", err)
	}
	if !configResp.DemoMode {
		t.Fatalf("expected demo_mode to be true in /api/config, got false")
	}
}

func TestFormatServerURL(t *testing.T) {
	tests := []struct {
		addr     string
		basePath string
		want     string
	}{
		{addr: ":8080", basePath: "/", want: "http://localhost:8080/"},
		{addr: ":8080", basePath: "", want: "http://localhost:8080/"},
		{addr: "0.0.0.0:8080", basePath: "/", want: "http://localhost:8080/"},
		{addr: "127.0.0.1:8080", basePath: "/", want: "http://127.0.0.1:8080/"},
		{addr: "192.168.1.50:9000", basePath: "/mqtt-dashboard", want: "http://192.168.1.50:9000/mqtt-dashboard/"},
		{addr: "192.168.1.50:9000", basePath: "/mqtt-dashboard/", want: "http://192.168.1.50:9000/mqtt-dashboard/"},
		{addr: ":80", basePath: "/", want: "http://localhost/"},
		{addr: "localhost:8080", basePath: "/", want: "http://localhost:8080/"},
		{addr: "invalid-addr", basePath: "/", want: "http://localhost:invalid-addr/"},
	}

	for _, tt := range tests {
		got := formatServerURL(tt.addr, tt.basePath)
		if got != tt.want {
			t.Errorf("formatServerURL(%q, %q) = %q, want %q", tt.addr, tt.basePath, got, tt.want)
		}
	}
}

func TestPrintBanner(t *testing.T) {
	var buf bytes.Buffer
	printBanner(&buf, "1.14.0", "http://localhost:8080/", "./data", false)
	out := buf.String()

	if !strings.Contains(out, "MQTT Dashboard v-1.14.0") {
		t.Errorf("banner missing version header, got %q", out)
	}
	if !strings.Contains(out, "➜  URL:   http://localhost:8080/") {
		t.Errorf("banner missing URL, got %q", out)
	}
	if !strings.Contains(out, "➜  Storage: ./data") {
		t.Errorf("banner missing storage line, got %q", out)
	}
	if strings.Contains(out, "demo mode") {
		t.Errorf("banner unexpectedly contained demo mode, got %q", out)
	}

	buf.Reset()
	printBanner(&buf, "1.14.0", "http://localhost:8080/", "./data", true, true)
	outDemo := buf.String()
	if !strings.Contains(outDemo, "(demo mode)") {
		t.Errorf("banner missing demo mode indicator, got %q", outDemo)
	}
	if !strings.Contains(outDemo, "➜  MCP:   http://localhost:8080/mcp") {
		t.Errorf("banner missing MCP URL indicator, got %q", outDemo)
	}
}

func TestBuildRouter_MCPEnabledAndDisabled(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head></html>")},
	}

	// 1. Disabled by default: /mcp returns 404 (not SPA index.html)
	routerDisabled := buildRouter(database, registry, scheduler, logicEngine, ws.NewHub(registry, database), t.TempDir(), testFS, "/", false, false, false)
	req := httptest.NewRequest(http.MethodGet, "/mcp", nil)
	rec := httptest.NewRecorder()
	routerDisabled.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("GET /mcp when disabled = %d, want 404", rec.Code)
	}

	// 2. Enabled: GET /mcp returns 200 JSON status and POST /mcp handles JSON-RPC
	routerEnabled := buildRouter(database, registry, scheduler, logicEngine, ws.NewHub(registry, database), t.TempDir(), testFS, "/", false, false, true)
	var generatedToken string
	_ = database.QueryRow(`SELECT mcp_token FROM app_settings WHERE id = 1`).Scan(&generatedToken)

	req = httptest.NewRequest(http.MethodGet, "/mcp", nil)
	req.Header.Set("Authorization", "Bearer "+generatedToken)
	rec = httptest.NewRecorder()
	routerEnabled.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"mqtt-dashboard"`) {
		t.Fatalf("GET /mcp when enabled = %d, body = %s", rec.Code, rec.Body.String())
	}

	postReq := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	postReq.Header.Set("Content-Type", "application/json")
	postReq.Header.Set("Authorization", "Bearer "+generatedToken)
	postRec := httptest.NewRecorder()
	routerEnabled.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusOK || postRec.Header().Get("Mcp-Session-Id") == "" {
		t.Fatalf("POST /mcp ping status = %d, body = %s", postRec.Code, postRec.Body.String())
	}
}

func TestBuildRouter_RequestLogging(t *testing.T) {
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()

	// In debug mode, requests route through router with httplog enabled
	router := buildRouter(database, registry, scheduler, logicEngine, ws.NewHub(registry, database), t.TempDir(), fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html></html>")},
	}, "/", false, true)

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("health status = %d, want 200", rec.Code)
	}
}

func TestFormatServerURL_EdgeCases(t *testing.T) {
	cases := []struct {
		addr     string
		basePath string
		want     string
	}{
		{":80", "/", "http://localhost/"},
		{":80", "/sub", "http://localhost/sub/"},
		{"0.0.0.0:8080", "/", "http://localhost:8080/"},
		{"[::]:8080", "/", "http://localhost:8080/"},
		{"8080", "/", "http://localhost:8080/"},
		{"example.com:80", "/", "http://example.com/"},
		{"example.com:9000", "/app/", "http://example.com:9000/app/"},
	}
	for _, tc := range cases {
		got := formatServerURL(tc.addr, tc.basePath)
		if got != tc.want {
			t.Errorf("formatServerURL(%q, %q) = %q, want %q", tc.addr, tc.basePath, got, tc.want)
		}
	}
}

func TestPrecomputeIndexHTML_Errors(t *testing.T) {
	// 1. Missing index.html
	_, err := precomputeIndexHTML(fstest.MapFS{}, "/")
	if err == nil {
		t.Error("expected error for missing index.html")
	}

	// 2. Missing </head> tag
	_, err = precomputeIndexHTML(fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><body>hello</body></html>")},
	}, "/")
	if err == nil {
		t.Error("expected error for missing </head>")
	}
}

func TestServeIndex_Error(t *testing.T) {
	rec := httptest.NewRecorder()
	serveIndex(rec, nil, errors.New("fail"))
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("serveIndex with error status = %d, want 500", rec.Code)
	}
}

func TestBuildRouter_AuthIntegration(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "auth_test.db")
	database, err := db.InitDB(dbPath)
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	registry := mqttclient.NewRegistry(database)
	scheduler, err := cron.NewScheduler(registry)
	if err != nil {
		t.Fatalf("NewScheduler: %v", err)
	}
	logicEngine := logic.NewEngine(registry)
	defer logicEngine.Stop()
	wsHub := ws.NewHub(registry, database)

	runtimeCfg := config.RuntimeConfig{
		HTTPAddr:            ":8080",
		BasePath:            "/",
		DataDir:             t.TempDir(),
		AuthUsername:        "admin",
		AuthPassword:        "mysecurepass",
		AuthSessionDuration: 24 * time.Hour,
		MCPEnabled:          true,
	}

	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head><body>App</body></html>")},
	}

	router := buildRouter(database, registry, scheduler, logicEngine, wsHub, t.TempDir(), testFS, "/", runtimeCfg)

	// 1. Health is open and reports auth_enabled = true
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health code = %d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `"auth_enabled":true`) {
		t.Fatalf("expected auth_enabled:true in /api/health, got: %s", rec.Body.String())
	}

	// 2. Protected endpoint /api/brokers returns 401 Unauthorized
	req = httptest.NewRequest(http.MethodGet, "/api/brokers", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/brokers without auth code = %d, want 401", rec.Code)
	}

	// 3. Login with correct credentials
	loginBody := `{"username":"admin","password":"mysecurepass"}`
	req = httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/auth/login code = %d, want 200", rec.Code)
	}

	cookies := rec.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == handlers.SessionCookieName {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil {
		t.Fatalf("session cookie not found in login response")
	}

	// 4. Protected endpoint /api/brokers returns 200 with session cookie
	req = httptest.NewRequest(http.MethodGet, "/api/brokers", nil)
	req.AddCookie(sessionCookie)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/brokers with cookie code = %d, want 200", rec.Code)
	}
}

func TestAppCore_Lifecycle(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "core-data")
	cfg := config.RuntimeConfig{
		HTTPAddr: ":8080",
		BasePath: "/",
		DataDir:  dataDir,
		LogLevel: "info",
	}
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head><body>App</body></html>")},
	}

	core, err := NewAppCore(cfg, testFS, "1.0.0-test")
	if err != nil {
		t.Fatalf("NewAppCore: %v", err)
	}
	defer core.Close()

	if core.Handler() == nil || core.WSHub() == nil {
		t.Fatal("expected non-nil Handler and WSHub")
	}
	if core.Config().DataDir != dataDir {
		t.Errorf("Config().DataDir = %q, want %q", core.Config().DataDir, dataDir)
	}

	// Health endpoint works through AppCore.Handler()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	core.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/health = %d, want 200", rec.Code)
	}

	// Configure logging helper handles valid and invalid levels gracefully
	configureLogging("debug")
	configureLogging("not-a-level")
	configureLogging("info")

	// Double Close is safe
	core.Close()
	core.Close()
}

func TestLoopbackMCPServer_OnDemandLifecycleAndFallback(t *testing.T) {
	// Occupy a port to verify automatic fallback to an ephemeral loopback port.
	busyLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen busy port: %v", err)
	}
	defer busyLn.Close()

	cfg := config.RuntimeConfig{
		HTTPAddr: busyLn.Addr().String(),
		BasePath: "/",
		DataDir:  filepath.Join(t.TempDir(), "mcp-loopback-data"),
		LogLevel: "info",
		MCPToken: "test-desktop-token",
	}
	testFS := fstest.MapFS{
		"index.html": &fstest.MapFile{Data: []byte("<html><head></head><body>App</body></html>")},
	}

	core, err := NewAppCore(cfg, testFS, "1.0.0-test")
	if err != nil {
		t.Fatalf("NewAppCore: %v", err)
	}
	defer core.Close()

	// Before EnableLoopbackMCP: no loopback URL or listener.
	if core.LoopbackMCPURL() != "" || core.LoopbackMCPRunning() {
		t.Fatalf("expected inactive loopback MCP before EnableLoopbackMCP")
	}

	// Enable loopback MCP while MCP setting is disabled: zero ports open, preview URL set.
	core.EnableLoopbackMCP()
	if core.LoopbackMCPRunning() {
		t.Fatal("expected loopback MCP not to listen while mcp_enabled=false")
	}
	if !strings.HasPrefix(core.LoopbackMCPURL(), "http://127.0.0.1:") {
		t.Fatalf("unexpected preview LoopbackMCPURL: %q", core.LoopbackMCPURL())
	}

	// Toggle MCP ON via PATCH /api/settings -> starts loopback listener on free port.
	patchOn := httptest.NewRequest(http.MethodPatch, "/api/settings", strings.NewReader(`{"mcp_enabled":true}`))
	patchOn.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	core.Handler().ServeHTTP(rec, patchOn)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH mcp_enabled=true status = %d, want 200", rec.Code)
	}
	if !core.LoopbackMCPRunning() {
		t.Fatal("expected loopback MCP to be running after mcp_enabled=true")
	}

	mcpURL := core.LoopbackMCPURL()
	if mcpURL == "http://"+busyLn.Addr().String()+"/mcp" {
		t.Fatalf("expected fallback away from busy port, got %q", mcpURL)
	}

	// Verify real HTTP POST to the loopback MCP server succeeds with Bearer token.
	rpcReq, _ := http.NewRequest(http.MethodPost, mcpURL, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
	rpcReq.Header.Set("Content-Type", "application/json")
	rpcReq.Header.Set("Authorization", "Bearer test-desktop-token")
	resp, err := http.DefaultClient.Do(rpcReq)
	if err != nil {
		t.Fatalf("POST loopback MCP: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("POST loopback MCP status = %d, want 200", resp.StatusCode)
	}

	// Toggle MCP OFF via PATCH /api/settings -> stops loopback listener cleanly.
	patchOff := httptest.NewRequest(http.MethodPatch, "/api/settings", strings.NewReader(`{"mcp_enabled":false}`))
	patchOff.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	core.Handler().ServeHTTP(rec, patchOff)
	if rec.Code != http.StatusOK {
		t.Fatalf("PATCH mcp_enabled=false status = %d, want 200", rec.Code)
	}
	if core.LoopbackMCPRunning() {
		t.Fatal("expected loopback MCP to stop after mcp_enabled=false")
	}
}




