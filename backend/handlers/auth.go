package handlers

import (
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"
)

const SessionCookieName = "mqtt_dashboard_session"

type contextKey string

const userContextKey = contextKey("user")

type AuthHandler struct {
	db               *sql.DB
	expectedUsername string
	expectedPassword string
	sessionDuration  time.Duration
	authEnabled      bool
	basePath         string
}

func NewAuthHandler(db *sql.DB, username, password string, duration time.Duration, authEnabled bool, basePath string) *AuthHandler {
	if duration <= 0 {
		duration = 7 * 24 * time.Hour
	}
	if basePath == "" {
		basePath = "/"
	}
	return &AuthHandler{
		db:               db,
		expectedUsername: username,
		expectedPassword: password,
		sessionDuration:  duration,
		authEnabled:      authEnabled,
		basePath:         basePath,
	}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authStatusResponse struct {
	AuthEnabled   bool    `json:"auth_enabled"`
	Authenticated bool    `json:"authenticated"`
	Username      *string `json:"username"`
}

// Login handles POST /api/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if !h.authEnabled {
		_ = json.NewEncoder(w).Encode(map[string]any{"success": true, "username": ""})
		return
	}

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request payload"})
		return
	}

	userMatch := subtle.ConstantTimeCompare([]byte(req.Username), []byte(h.expectedUsername)) == 1
	passMatch := subtle.ConstantTimeCompare([]byte(req.Password), []byte(h.expectedPassword)) == 1

	if !userMatch || !passMatch {
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Invalid username or password"})
		return
	}

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Failed to create session"})
		return
	}
	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(h.sessionDuration)

	_, err := h.db.Exec(`INSERT INTO auth_sessions (token, username, expires_at) VALUES (?, ?, ?)`,
		token, h.expectedUsername, expiresAt)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]string{"error": "Failed to save session"})
		return
	}

	isSecure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    token,
		Path:     h.basePath,
		Expires:  expiresAt,
		MaxAge:   int(h.sessionDuration.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecure,
	})

	_ = json.NewEncoder(w).Encode(map[string]any{
		"success":  true,
		"username": h.expectedUsername,
	})
}

// Logout handles POST /api/auth/logout.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if cookie, err := r.Cookie(SessionCookieName); err == nil && cookie.Value != "" {
		_, _ = h.db.Exec(`DELETE FROM auth_sessions WHERE token = ?`, cookie.Value)
	}

	isSecure := r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https"
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName,
		Value:    "",
		Path:     h.basePath,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecure,
	})

	_ = json.NewEncoder(w).Encode(map[string]any{"success": true})
}

// Status handles GET /api/auth/status.
func (h *AuthHandler) Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if !h.authEnabled {
		u := ""
		_ = json.NewEncoder(w).Encode(authStatusResponse{
			AuthEnabled:   false,
			Authenticated: true,
			Username:      &u,
		})
		return
	}

	cookie, err := r.Cookie(SessionCookieName)
	if err != nil || cookie.Value == "" {
		_ = json.NewEncoder(w).Encode(authStatusResponse{
			AuthEnabled:   true,
			Authenticated: false,
			Username:      nil,
		})
		return
	}

	var username string
	err = h.db.QueryRow(`SELECT username FROM auth_sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP`, cookie.Value).Scan(&username)
	if err != nil {
		_ = json.NewEncoder(w).Encode(authStatusResponse{
			AuthEnabled:   true,
			Authenticated: false,
			Username:      nil,
		})
		return
	}

	_ = json.NewEncoder(w).Encode(authStatusResponse{
		AuthEnabled:   true,
		Authenticated: true,
		Username:      &username,
	})
}
