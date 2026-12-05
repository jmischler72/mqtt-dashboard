import { useState, type FormEvent, useEffect } from "react";
import { useLocation, useNavigate } from "react-router-dom";
import {
  MdPerson,
  MdLock,
  MdVisibility,
  MdVisibilityOff,
  MdLogin,
} from "react-icons/md";
import { useAuth } from "../context/useAuth";
import { appPath } from "../runtime";

export default function LoginPage() {
  const { authEnabled, authenticated, loading, login } = useAuth();
  const navigate = useNavigate();
  const location = useLocation();

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [showPassword, setShowPassword] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // Target to redirect after successful login
  const fromLocation = (
    location.state as { from?: { pathname: string; search?: string } }
  )?.from;
  const redirectTarget = fromLocation
    ? `${fromLocation.pathname}${fromLocation.search ?? ""}`
    : "/dashboard";

  // If auth is disabled or user is already authenticated, redirect immediately
  useEffect(() => {
    if (!loading && (!authEnabled || authenticated)) {
      navigate(redirectTarget, { replace: true });
    }
  }, [loading, authEnabled, authenticated, navigate, redirectTarget]);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    if (!username.trim() || !password) {
      setError("Please enter both username and password");
      return;
    }

    try {
      setSubmitting(true);
      setError(null);
      await login(username.trim(), password);
      navigate(redirectTarget, { replace: true });
    } catch (err: unknown) {
      if (err instanceof Error) {
        try {
          const parsed = JSON.parse(err.message);
          setError(parsed.error || err.message);
        } catch {
          setError(err.message || "Invalid credentials");
        }
      } else {
        setError("Login failed");
      }
    } finally {
      setSubmitting(false);
    }
  };

  if (loading) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-base-200">
        <span className="loading loading-spinner loading-md text-primary" />
      </div>
    );
  }

  return (
    <div className="min-h-screen flex flex-col items-center justify-center p-4 bg-base-200">
      <div className="card w-full max-w-sm bg-base-100 border border-base-300 shadow-xl">
        <div className="card-body p-6 sm:p-8">
          <div className="flex flex-col items-center gap-2 mb-4 text-center">
            <img
              src={appPath("/logo.svg")}
              alt="MQTT Dashboard"
              className="h-10 w-auto mb-1"
            />
            <h1 className="text-xl font-bold tracking-tight">MQTT Dashboard</h1>
            <p className="text-xs text-base-content/60">
              Sign in with your instance credentials
            </p>
          </div>

          {error && (
            <div className="alert alert-error text-xs py-2 px-3 mb-4 rounded-lg flex items-center gap-2">
              <span>{error}</span>
            </div>
          )}

          <form onSubmit={handleSubmit} className="flex flex-col gap-4">
            <div className="form-control">
              <label className="label py-1" htmlFor="username-input">
                <span className="label-text text-xs font-medium">Username</span>
              </label>
              <div className="relative flex items-center">
                <MdPerson className="absolute left-3 text-base-content/40 text-base" />
                <input
                  id="username-input"
                  type="text"
                  autoFocus
                  autoComplete="username"
                  required
                  placeholder="admin"
                  className="input input-bordered input-sm w-full pl-9 text-sm"
                  value={username}
                  onChange={(e) => setUsername(e.target.value)}
                  disabled={submitting}
                />
              </div>
            </div>

            <div className="form-control">
              <label className="label py-1" htmlFor="password-input">
                <span className="label-text text-xs font-medium">Password</span>
              </label>
              <div className="relative flex items-center">
                <MdLock className="absolute left-3 text-base-content/40 text-base" />
                <input
                  id="password-input"
                  type={showPassword ? "text" : "password"}
                  autoComplete="current-password"
                  required
                  placeholder="••••••••"
                  className="input input-bordered input-sm w-full pl-9 pr-9 text-sm"
                  value={password}
                  onChange={(e) => setPassword(e.target.value)}
                  disabled={submitting}
                />
                <button
                  type="button"
                  tabIndex={-1}
                  className="absolute right-2 btn btn-ghost btn-xs btn-square text-base-content/50"
                  onClick={() => setShowPassword((prev) => !prev)}
                  title={showPassword ? "Hide password" : "Show password"}
                >
                  {showPassword ? (
                    <MdVisibilityOff className="text-sm" />
                  ) : (
                    <MdVisibility className="text-sm" />
                  )}
                </button>
              </div>
            </div>

            <button
              type="submit"
              disabled={submitting}
              className="btn btn-primary btn-sm w-full mt-2 gap-2"
            >
              {submitting ? (
                <span className="loading loading-spinner loading-xs" />
              ) : (
                <MdLogin className="text-base" />
              )}
              <span>Sign In</span>
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}
