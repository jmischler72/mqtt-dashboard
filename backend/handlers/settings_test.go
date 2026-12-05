package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"mqtt-dashboard/handlers"
	"mqtt-dashboard/models"
)

type noopRegistry struct{}

func (noopRegistry) SetSaveSysTopics(_ bool) {}

func newSettingsRouter(h *handlers.SettingsHandler) chi.Router {
	r := chi.NewRouter()
	r.Get("/api/settings", h.GetSettings)
	r.Put("/api/settings", h.UpdateSettings)
	r.Get("/api/settings/history-size", h.GetHistorySize)
	r.Delete("/api/settings/history", h.ClearHistory)
	r.Patch("/api/settings", h.PatchSettings)
	r.Post("/api/settings/mcp-token/regenerate", h.RegenerateMCPToken)
	return r
}

func TestGetSettings_Default(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if s.RetentionPeriodHours != 24 {
		t.Errorf("retention_period_hours = %d, want 24", s.RetentionPeriodHours)
	}
}

func TestUpdateSettings_Success(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	body := jsonBody(t, models.AppSettings{RetentionPeriodHours: 48})
	req := httptest.NewRequest(http.MethodPut, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if s.RetentionPeriodHours != 48 {
		t.Errorf("retention_period_hours = %d, want 48", s.RetentionPeriodHours)
	}
}

func TestUpdateSettings_BelowMinimum(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	body := jsonBody(t, models.AppSettings{RetentionPeriodHours: 10})
	req := httptest.NewRequest(http.MethodPut, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestUpdateSettings_InvalidJSON(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	req := httptest.NewRequest(http.MethodPut, "/api/settings", strings.NewReader("{bad}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestGetHistorySize_ReturnsZeroOnEmpty(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/settings/history-size", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body map[string]int64
	decodeJSON(t, rec.Body, &body)
	if _, ok := body["size_bytes"]; !ok {
		t.Error("response missing size_bytes field")
	}
}

func TestClearHistory_DeletesRecords(t *testing.T) {
	db := setupTestDB(t)
	db.Exec(`INSERT INTO mqtt_history (broker_id, topic, payload) VALUES ('b1', 'test/topic', 'hello')`)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	req := httptest.NewRequest(http.MethodDelete, "/api/settings/history", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}
	var count int
	db.QueryRow(`SELECT COUNT(*) FROM mqtt_history`).Scan(&count)
	if count != 0 {
		t.Errorf("expected 0 records after clear, got %d", count)
	}
}

func TestPatchSettings_UpdateRetentionOnly(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	hours := 48
	body := jsonBody(t, map[string]any{"retention_period_hours": hours})
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if s.RetentionPeriodHours != 48 {
		t.Errorf("retention_period_hours = %d, want 48", s.RetentionPeriodHours)
	}
}

func TestPatchSettings_UpdateSaveSysTopics(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	save := true
	body := jsonBody(t, map[string]any{"save_sys_topics": save})
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if !s.SaveSysTopics {
		t.Error("expected save_sys_topics = true")
	}
}

func TestPatchSettings_NoFields(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	body := jsonBody(t, map[string]any{})
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestPatchSettings_BelowMinimum(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	body := jsonBody(t, map[string]any{"retention_period_hours": 1})
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestPatchSettings_InvalidJSON(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	req := httptest.NewRequest(http.MethodPatch, "/api/settings", strings.NewReader("{bad}"))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestUpdateSettings_Persistence(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	body := jsonBody(t, models.AppSettings{RetentionPeriodHours: 72})
	putReq := httptest.NewRequest(http.MethodPut, "/api/settings", body)
	putReq.Header.Set("Content-Type", "application/json")
	putRec := httptest.NewRecorder()
	r.ServeHTTP(putRec, putReq)

	if putRec.Code != http.StatusOK {
		t.Fatalf("PUT status = %d, want 200", putRec.Code)
	}

	getReq := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	getRec := httptest.NewRecorder()
	r.ServeHTTP(getRec, getReq)

	var s models.AppSettings
	decodeJSON(t, getRec.Body, &s)
	if s.RetentionPeriodHours != 72 {
		t.Errorf("after update: retention_period_hours = %d, want 72", s.RetentionPeriodHours)
	}
}

func TestGetSettings_FallbackDefaults(t *testing.T) {
	db := setupTestDB(t)
	db.Exec(`DELETE FROM app_settings`) // empty table forces scan error fallback
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if s.RetentionPeriodHours != 24 || s.SaveSysTopics {
		t.Errorf("expected default settings {24 false}, got %+v", s)
	}
}

func TestPatchSettings_FallbackDefaults(t *testing.T) {
	db := setupTestDB(t)
	db.Exec(`DELETE FROM app_settings`) // empty table
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)

	save := true
	body := jsonBody(t, map[string]any{"save_sys_topics": save})
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
}

type mockMCPSetter struct {
	enabled bool
}

func (m *mockMCPSetter) SetEnabled(v bool) {
	m.enabled = v
}

func TestPatchSettings_MCPEnabled(t *testing.T) {
	db := setupTestDB(t)
	mcpSetter := &mockMCPSetter{}
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	h.SetMCPStateSetter(mcpSetter)
	r := newSettingsRouter(h)

	body := jsonBody(t, map[string]any{"mcp_enabled": true})
	req := httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if !s.MCPEnabled {
		t.Errorf("expected mcp_enabled = true, got false")
	}
	if !mcpSetter.enabled {
		t.Errorf("expected mcpSetter.enabled = true, got false")
	}

	// Disable again
	body = jsonBody(t, map[string]any{"mcp_enabled": false})
	req = httptest.NewRequest(http.MethodPatch, "/api/settings", body)
	req.Header.Set("Content-Type", "application/json")
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	decodeJSON(t, rec.Body, &s)
	if s.MCPEnabled || mcpSetter.enabled {
		t.Errorf("expected mcp_enabled = false, got true")
	}

	// 1. Invalid JSON
	req = httptest.NewRequest(http.MethodPatch, "/api/settings", strings.NewReader("{bad}"))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad JSON, got %d", rec.Code)
	}

	// 2. Empty fields
	req = httptest.NewRequest(http.MethodPatch, "/api/settings", jsonBody(t, map[string]any{}))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty patch, got %d", rec.Code)
	}

	// 3. Retention below 24
	req = httptest.NewRequest(http.MethodPatch, "/api/settings", jsonBody(t, map[string]any{"retention_period_hours": 12}))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for retention < 24, got %d", rec.Code)
	}

	// 4. Update save_sys_topics
	req = httptest.NewRequest(http.MethodPatch, "/api/settings", jsonBody(t, map[string]any{"save_sys_topics": true}))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for save_sys_topics patch, got %d", rec.Code)
	}
	decodeJSON(t, rec.Body, &s)
	if !s.SaveSysTopics {
		t.Errorf("expected save_sys_topics = true")
	}
}

func TestClearHistory_DBError(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)
	db.Close()

	req := httptest.NewRequest(http.MethodDelete, "/api/settings/history", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

func TestGetHistorySize_DBError(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	r := newSettingsRouter(h)
	db.Close()

	req := httptest.NewRequest(http.MethodGet, "/api/settings/history-size", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var res map[string]int64
	decodeJSON(t, rec.Body, &res)
	if res["size_bytes"] != 0 {
		t.Errorf("expected size_bytes = 0, got %d", res["size_bytes"])
	}
}

type mockMCPManager struct {
	token string
}

func (m *mockMCPManager) GetToken() string { return m.token }
func (m *mockMCPManager) SetToken(t string) { m.token = t }

func TestSettingsHandler_MCPTokenAndRegenerate(t *testing.T) {
	db := setupTestDB(t)
	h := handlers.NewSettingsHandler(db, noopRegistry{})
	mgr := &mockMCPManager{token: "initial-mcp-token"}
	h.SetMCPTokenManager(mgr, false)
	r := newSettingsRouter(h)

	// 1. GET /api/settings returns mcp_token
	req := httptest.NewRequest(http.MethodGet, "/api/settings", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var s models.AppSettings
	decodeJSON(t, rec.Body, &s)
	if s.MCPToken != "initial-mcp-token" {
		t.Errorf("expected mcp_token 'initial-mcp-token', got %q", s.MCPToken)
	}

	// 2. POST /api/settings/mcp-token/regenerate creates a new token
	regenReq := httptest.NewRequest(http.MethodPost, "/api/settings/mcp-token/regenerate", nil)
	regenRec := httptest.NewRecorder()
	r.ServeHTTP(regenRec, regenReq)
	if regenRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on regenerate, got %d", regenRec.Code)
	}
	var regenRes map[string]string
	decodeJSON(t, regenRec.Body, &regenRes)
	newToken := regenRes["mcp_token"]
	if !strings.HasPrefix(newToken, "mcp_") {
		t.Errorf("expected prefix mcp_, got %q", newToken)
	}
	if mgr.GetToken() != newToken {
		t.Errorf("expected manager token updated to %q, got %q", newToken, mgr.GetToken())
	}

	// 3. Locked token returns 400
	hLocked := handlers.NewSettingsHandler(db, noopRegistry{})
	hLocked.SetMCPTokenManager(mgr, true)
	rLocked := newSettingsRouter(hLocked)

	regenReqLocked := httptest.NewRequest(http.MethodPost, "/api/settings/mcp-token/regenerate", nil)
	regenRecLocked := httptest.NewRecorder()
	rLocked.ServeHTTP(regenRecLocked, regenReqLocked)
	if regenRecLocked.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when regenerating locked token, got %d", regenRecLocked.Code)
	}
}


