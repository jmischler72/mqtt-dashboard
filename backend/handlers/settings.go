package handlers

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"

	"mqtt-dashboard/models"
)

// SysTopicsSetter is satisfied by BrokerRegistry.
type SysTopicsSetter interface {
	SetSaveSysTopics(v bool)
}

// MCPStateSetter allows dynamically enabling or disabling the MCP server endpoints.
type MCPStateSetter interface {
	SetEnabled(v bool)
}

// MCPTokenManager allows reading and updating the MCP server token.
type MCPTokenManager interface {
	GetToken() string
	SetToken(token string)
}

// patchSettingsRequest holds optional fields for partial settings updates.
// A nil pointer means "not provided / do not change".
type patchSettingsRequest struct {
	RetentionPeriodHours *int  `json:"retention_period_hours"`
	SaveSysTopics        *bool `json:"save_sys_topics"`
	MCPEnabled           *bool `json:"mcp_enabled"`
}

type SettingsHandler struct {
	db              *sql.DB
	registry        SysTopicsSetter
	mcpSetter       MCPStateSetter
	mcpTokenManager MCPTokenManager
	fixedMCPToken   bool
}

func NewSettingsHandler(db *sql.DB, registry SysTopicsSetter) *SettingsHandler {
	return &SettingsHandler{db: db, registry: registry}
}

func (h *SettingsHandler) SetMCPStateSetter(setter MCPStateSetter) {
	h.mcpSetter = setter
}

func (h *SettingsHandler) SetMCPTokenManager(manager MCPTokenManager, isFixed bool) {
	h.mcpTokenManager = manager
	h.fixedMCPToken = isFixed
}

func (h *SettingsHandler) GetSettings(w http.ResponseWriter, r *http.Request) {
	var settings models.AppSettings
	row := h.db.QueryRow(`SELECT retention_period_hours, COALESCE(save_sys_topics, 0), COALESCE(mcp_enabled, 0) FROM app_settings WHERE id = 1`)
	if err := row.Scan(&settings.RetentionPeriodHours, &settings.SaveSysTopics, &settings.MCPEnabled); err != nil {
		settings.RetentionPeriodHours = 24
		settings.SaveSysTopics = false
		settings.MCPEnabled = false
	}
	if h.mcpTokenManager != nil {
		settings.MCPToken = h.mcpTokenManager.GetToken()
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}

// RegenerateMCPToken generates a new random token and updates the database and MCP server.
func (h *SettingsHandler) RegenerateMCPToken(w http.ResponseWriter, r *http.Request) {
	if h.fixedMCPToken {
		http.Error(w, "MCP token is locked by environment variable or config file", http.StatusBadRequest)
		return
	}
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		http.Error(w, "failed to generate token", http.StatusInternalServerError)
		return
	}
	newToken := "mcp_" + hex.EncodeToString(b)
	if _, err := h.db.Exec(`UPDATE app_settings SET mcp_token = ? WHERE id = 1`, newToken); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if h.mcpTokenManager != nil {
		h.mcpTokenManager.SetToken(newToken)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"mcp_token": newToken})
}

func (h *SettingsHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	var settings models.AppSettings
	if err := json.NewDecoder(r.Body).Decode(&settings); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if settings.RetentionPeriodHours < 24 {
		http.Error(w, "retention_period_hours must be >= 24", http.StatusBadRequest)
		return
	}
	if _, err := h.db.Exec(`UPDATE app_settings SET retention_period_hours = ?, save_sys_topics = ?, mcp_enabled = ? WHERE id = 1`, settings.RetentionPeriodHours, settings.SaveSysTopics, settings.MCPEnabled); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	h.registry.SetSaveSysTopics(settings.SaveSysTopics)
	if h.mcpSetter != nil {
		h.mcpSetter.SetEnabled(settings.MCPEnabled)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(settings)
}

func (h *SettingsHandler) GetHistorySize(w http.ResponseWriter, r *http.Request) {
	var sizeBytes int64
	row := h.db.QueryRow(`SELECT COALESCE(SUM(pgsize), 0) FROM dbstat WHERE name = 'mqtt_history'`)
	if err := row.Scan(&sizeBytes); err != nil {
		sizeBytes = 0
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int64{"size_bytes": sizeBytes})
}

func (h *SettingsHandler) ClearHistory(w http.ResponseWriter, r *http.Request) {
	if _, err := h.db.Exec(`DELETE FROM mqtt_history`); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	if _, err := h.db.Exec(`VACUUM`); err != nil {
		slog.Warn("vacuum failed after clear history", "err", err)
	}
	w.WriteHeader(http.StatusNoContent)
}

// PatchSettings performs a partial update: only the fields present in the
// request body are written; omitted fields keep their current DB values.
func (h *SettingsHandler) PatchSettings(w http.ResponseWriter, r *http.Request) {
	var patch patchSettingsRequest
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if patch.RetentionPeriodHours == nil && patch.SaveSysTopics == nil && patch.MCPEnabled == nil {
		http.Error(w, "no fields to update", http.StatusBadRequest)
		return
	}
	if patch.RetentionPeriodHours != nil && *patch.RetentionPeriodHours < 24 {
		http.Error(w, "retention_period_hours must be >= 24", http.StatusBadRequest)
		return
	}

	// Read current values so untouched fields are preserved.
	var current models.AppSettings
	row := h.db.QueryRow(`SELECT retention_period_hours, COALESCE(save_sys_topics, 0), COALESCE(mcp_enabled, 0) FROM app_settings WHERE id = 1`)
	if err := row.Scan(&current.RetentionPeriodHours, &current.SaveSysTopics, &current.MCPEnabled); err != nil {
		current.RetentionPeriodHours = 24
		current.SaveSysTopics = false
		current.MCPEnabled = false
	}

	if patch.RetentionPeriodHours != nil {
		current.RetentionPeriodHours = *patch.RetentionPeriodHours
	}
	if patch.SaveSysTopics != nil {
		current.SaveSysTopics = *patch.SaveSysTopics
	}
	if patch.MCPEnabled != nil {
		current.MCPEnabled = *patch.MCPEnabled
	}

	if _, err := h.db.Exec(`UPDATE app_settings SET retention_period_hours = ?, save_sys_topics = ?, mcp_enabled = ? WHERE id = 1`,
		current.RetentionPeriodHours, current.SaveSysTopics, current.MCPEnabled); err != nil {
		http.Error(w, "db error", http.StatusInternalServerError)
		return
	}
	h.registry.SetSaveSysTopics(current.SaveSysTopics)
	if h.mcpSetter != nil && patch.MCPEnabled != nil {
		h.mcpSetter.SetEnabled(current.MCPEnabled)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(current)
}
