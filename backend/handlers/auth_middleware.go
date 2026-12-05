package handlers

import (
	"context"
	"database/sql"
	"net/http"
)

// RequireAuth returns a middleware that checks if the user has an active session cookie.
// If auth is not enabled, all requests are allowed through.
// If auth is enabled and the session is missing or expired, it returns 401 Unauthorized.
func RequireAuth(db *sql.DB, authEnabled bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !authEnabled {
				next.ServeHTTP(w, r)
				return
			}

			cookie, err := r.Cookie(SessionCookieName)
			if err != nil || cookie.Value == "" {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"Unauthorized"}`))
				return
			}

			var username string
			err = db.QueryRow(`SELECT username FROM auth_sessions WHERE token = ? AND expires_at > CURRENT_TIMESTAMP`, cookie.Value).Scan(&username)
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"Unauthorized"}`))
				return
			}

			ctx := context.WithValue(r.Context(), userContextKey, username)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
