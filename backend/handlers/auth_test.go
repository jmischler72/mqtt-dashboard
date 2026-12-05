package handlers_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"mqtt-dashboard/handlers"
)

func TestAuthHandler_DisabledAuth(t *testing.T) {
	database := setupTestDB(t)
	authH := handlers.NewAuthHandler(database, "admin", "password", 24*time.Hour, false, "/")

	// Status when auth is disabled
	req := httptest.NewRequest(http.MethodGet, "/api/auth/status", nil)
	rec := httptest.NewRecorder()
	authH.Status(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var status struct {
		AuthEnabled   bool    `json:"auth_enabled"`
		Authenticated bool    `json:"authenticated"`
		Username      *string `json:"username"`
	}
	decodeJSON(t, rec.Body, &status)
	if status.AuthEnabled {
		t.Errorf("expected AuthEnabled = false")
	}
	if !status.Authenticated {
		t.Errorf("expected Authenticated = true when auth is disabled")
	}

	// Middleware should allow all
	mw := handlers.RequireAuth(database, false)
	called := false
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	}))

	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, httptest.NewRequest(http.MethodGet, "/api/protected", nil))
	if !called || rec2.Code != http.StatusOK {
		t.Errorf("expected middleware to pass through when auth is disabled")
	}
}

func TestAuthHandler_LoginAndSession(t *testing.T) {
	database := setupTestDB(t)
	authH := handlers.NewAuthHandler(database, "admin", "secretpass", 24*time.Hour, true, "/")
	mw := handlers.RequireAuth(database, true)

	// 1. Initial status before login: not authenticated
	statusReq := httptest.NewRequest(http.MethodGet, "/api/auth/status", nil)
	statusRec := httptest.NewRecorder()
	authH.Status(statusRec, statusReq)
	if statusRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", statusRec.Code)
	}

	var statusBefore struct {
		AuthEnabled   bool    `json:"auth_enabled"`
		Authenticated bool    `json:"authenticated"`
		Username      *string `json:"username"`
	}
	decodeJSON(t, statusRec.Body, &statusBefore)
	if !statusBefore.AuthEnabled || statusBefore.Authenticated || statusBefore.Username != nil {
		t.Fatalf("expected authEnabled=true, authenticated=false, got %#v", statusBefore)
	}

	// 2. Protected route should return 401 without cookie
	protectedHandler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	noAuthRec := httptest.NewRecorder()
	protectedHandler.ServeHTTP(noAuthRec, httptest.NewRequest(http.MethodGet, "/api/protected", nil))
	if noAuthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on protected route, got %d", noAuthRec.Code)
	}

	// 3. Failed login with wrong credentials
	badLoginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", jsonBody(t, map[string]string{
		"username": "admin",
		"password": "wrongpassword",
	}))
	badLoginRec := httptest.NewRecorder()
	authH.Login(badLoginRec, badLoginReq)
	if badLoginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on bad login, got %d", badLoginRec.Code)
	}

	// 4. Successful login
	goodLoginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", jsonBody(t, map[string]string{
		"username": "admin",
		"password": "secretpass",
	}))
	goodLoginRec := httptest.NewRecorder()
	authH.Login(goodLoginRec, goodLoginReq)
	if goodLoginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on good login, got %d", goodLoginRec.Code)
	}

	cookies := goodLoginRec.Result().Cookies()
	var sessionCookie *http.Cookie
	for _, c := range cookies {
		if c.Name == handlers.SessionCookieName {
			sessionCookie = c
			break
		}
	}
	if sessionCookie == nil || sessionCookie.Value == "" {
		t.Fatalf("expected session cookie to be set")
	}

	// 5. Status check with session cookie
	statusReq2 := httptest.NewRequest(http.MethodGet, "/api/auth/status", nil)
	statusReq2.AddCookie(sessionCookie)
	statusRec2 := httptest.NewRecorder()
	authH.Status(statusRec2, statusReq2)

	var statusAfter struct {
		AuthEnabled   bool    `json:"auth_enabled"`
		Authenticated bool    `json:"authenticated"`
		Username      *string `json:"username"`
	}
	decodeJSON(t, statusRec2.Body, &statusAfter)
	if !statusAfter.AuthEnabled || !statusAfter.Authenticated || statusAfter.Username == nil || *statusAfter.Username != "admin" {
		t.Fatalf("expected authenticated=true with username admin, got %#v", statusAfter)
	}

	// 6. Protected route now succeeds with cookie
	authRec := httptest.NewRecorder()
	authedReq := httptest.NewRequest(http.MethodGet, "/api/protected", nil)
	authedReq.AddCookie(sessionCookie)
	protectedHandler.ServeHTTP(authRec, authedReq)
	if authRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on protected route with cookie, got %d", authRec.Code)
	}

	// 7. Logout
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.AddCookie(sessionCookie)
	logoutRec := httptest.NewRecorder()
	authH.Logout(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on logout, got %d", logoutRec.Code)
	}

	// 8. Protected route now rejected because session was revoked in DB
	authRecRevoked := httptest.NewRecorder()
	protectedHandler.ServeHTTP(authRecRevoked, authedReq)
	if authRecRevoked.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on protected route after logout, got %d", authRecRevoked.Code)
	}
}
