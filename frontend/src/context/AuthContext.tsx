import { useState, useEffect, useCallback, type ReactNode } from "react";
import { api } from "../api/client";
import { AuthContext } from "./authContextDef";

export function AuthProvider({ children }: { children: ReactNode }) {
  const [authEnabled, setAuthEnabled] = useState(false);
  const [authenticated, setAuthenticated] = useState(false);
  const [username, setUsername] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const refreshAuth = useCallback(async () => {
    try {
      const status = await api.getAuthStatus();
      setAuthEnabled(status.auth_enabled);
      setAuthenticated(status.authenticated);
      setUsername(status.username);
    } catch {
      setAuthenticated(false);
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    let isMounted = true;
    api
      .getAuthStatus()
      .then((status) => {
        if (!isMounted) return;
        setAuthEnabled(status.auth_enabled);
        setAuthenticated(status.authenticated);
        setUsername(status.username);
      })
      .catch(() => {
        if (!isMounted) return;
        setAuthenticated(false);
      })
      .finally(() => {
        if (!isMounted) return;
        setLoading(false);
      });

    const handleUnauthorized = () => {
      setAuthenticated(false);
      setUsername(null);
    };

    window.addEventListener("mqtt:unauthorized", handleUnauthorized);
    return () => {
      isMounted = false;
      window.removeEventListener("mqtt:unauthorized", handleUnauthorized);
    };
  }, []);

  const login = async (user: string, pass: string) => {
    const res = await api.login(user, pass);
    if (res.success) {
      setAuthenticated(true);
      setUsername(res.username);
    }
  };

  const logout = async () => {
    try {
      await api.logout();
    } finally {
      setAuthenticated(false);
      setUsername(null);
    }
  };

  return (
    <AuthContext.Provider
      value={{
        authEnabled,
        authenticated,
        username,
        loading,
        login,
        logout,
        refreshAuth,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}
