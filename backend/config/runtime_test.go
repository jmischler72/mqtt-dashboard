package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRuntimeConfig_Defaults(t *testing.T) {
	t.Setenv("MQTT_DASHBOARD_CONFIG", "")
	t.Setenv("MQTT_DASHBOARD_HTTP_ADDR", "")
	t.Setenv("MQTT_DASHBOARD_BASE_PATH", "")
	t.Setenv("MQTT_DASHBOARD_DATA_DIR", "")
	t.Setenv("MQTT_DASHBOARD_SEED_FILE", "")
	t.Setenv("MQTT_DASHBOARD_LOG_LEVEL", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("MQTT_DASHBOARD_DEMO_MODE", "")
	t.Setenv("MQTT_DASHBOARD_MCP_ENABLED", "")
	t.Setenv("MCP_ENABLED", "")

	cfg, err := LoadRuntimeConfig()
	if err != nil {
		t.Fatalf("LoadRuntimeConfig: %v", err)
	}
	if cfg.HTTPAddr != ":8080" || cfg.BasePath != "/" || cfg.DataDir != "./data" || cfg.LogLevel != "info" || cfg.SeedConfigFile != "" || cfg.DemoMode || cfg.MCPEnabled {
		t.Fatalf("unexpected defaults: %#v", cfg)
	}
}

func TestLoadRuntimeConfig_TOMLThenEnvironment(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	contents := `[server]
http_addr = "127.0.0.1:8080"
base_path = "/dashboard"

[storage]
data_dir = "/var/lib/mqtt-dashboard"

[logging]
level = "warn"

[seed]
file = "/etc/mqtt-dashboard/seed.json"
`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MQTT_DASHBOARD_CONFIG", path)
	t.Setenv("MQTT_DASHBOARD_HTTP_ADDR", "127.0.0.1:8181")
	t.Setenv("MQTT_DASHBOARD_BASE_PATH", "")
	t.Setenv("MQTT_DASHBOARD_DATA_DIR", "")
	t.Setenv("MQTT_DASHBOARD_SEED_FILE", "")
	t.Setenv("MQTT_DASHBOARD_LOG_LEVEL", "debug")
	t.Setenv("LOG_LEVEL", "")

	cfg, err := LoadRuntimeConfig()
	if err != nil {
		t.Fatalf("LoadRuntimeConfig: %v", err)
	}
	if cfg.HTTPAddr != "127.0.0.1:8181" || cfg.BasePath != "/dashboard/" || cfg.DataDir != "/var/lib/mqtt-dashboard" || cfg.SeedConfigFile != "/etc/mqtt-dashboard/seed.json" || cfg.LogLevel != "debug" {
		t.Fatalf("unexpected resolved config: %#v", cfg)
	}
}

func TestLoadRuntimeConfig_SeedFileEnvOverridesTOML(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	contents := `[seed]
file = "/etc/mqtt-dashboard/seed.json"
`
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MQTT_DASHBOARD_CONFIG", path)
	t.Setenv("MQTT_DASHBOARD_SEED_FILE", "/custom/seed.json")

	cfg, err := LoadRuntimeConfig()
	if err != nil {
		t.Fatalf("LoadRuntimeConfig: %v", err)
	}
	if cfg.SeedConfigFile != "/custom/seed.json" {
		t.Fatalf("expected SeedConfigFile to be /custom/seed.json, got %q", cfg.SeedConfigFile)
	}
}

func TestLoadRuntimeConfig_IgnoresLegacyConfigFileEnv(t *testing.T) {
	t.Setenv("MQTT_DASHBOARD_CONFIG", "")
	t.Setenv("MQTT_DASHBOARD_SEED_FILE", "")
	t.Setenv("CONFIG_FILE", "/legacy/config.json")
	t.Setenv("MQTT_DASHBOARD_CONFIG_FILE", "/legacy/mqtt_config.json")

	cfg, err := LoadRuntimeConfig()
	if err != nil {
		t.Fatalf("LoadRuntimeConfig: %v", err)
	}
	if cfg.SeedConfigFile != "" {
		t.Fatalf("expected legacy CONFIG_FILE to be ignored, got %q", cfg.SeedConfigFile)
	}
}

func TestLoadRuntimeConfig_RejectsInvalidBasePath(t *testing.T) {
	t.Setenv("MQTT_DASHBOARD_CONFIG", "")
	t.Setenv("MQTT_DASHBOARD_BASE_PATH", "/dashboard/../private")
	if _, err := LoadRuntimeConfig(); err == nil {
		t.Fatal("LoadRuntimeConfig accepted a base path with '..'")
	}

	t.Setenv("MQTT_DASHBOARD_BASE_PATH", "relative_no_slash")
	if _, err := LoadRuntimeConfig(); err == nil {
		t.Fatal("LoadRuntimeConfig accepted a base path without leading slash")
	}

	t.Setenv("MQTT_DASHBOARD_BASE_PATH", "/./")
	cfg, err := LoadRuntimeConfig()
	if err != nil || cfg.BasePath != "/" {
		t.Fatalf("expected /./ to normalize to /, got %q (err=%v)", cfg.BasePath, err)
	}
}

func TestLoadRuntimeConfig_ValidationErrors(t *testing.T) {
	t.Setenv("MQTT_DASHBOARD_CONFIG", "")
	t.Setenv("MQTT_DASHBOARD_HTTP_ADDR", "not-a-valid-host-port")
	if _, err := LoadRuntimeConfig(); err == nil {
		t.Fatal("expected error for invalid HTTP address")
	}
}

func TestLoadRuntimeConfig_RelativeSeedFileResolvesRelativeToTOML(t *testing.T) {
	dir := t.TempDir()
	tomlPath := filepath.Join(dir, "config.toml")
	contents := `[seed]
file = "relative-seed.json"
`
	if err := os.WriteFile(tomlPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MQTT_DASHBOARD_CONFIG", tomlPath)
	t.Setenv("MQTT_DASHBOARD_SEED_FILE", "")

	cfg, err := LoadRuntimeConfig()
	if err != nil {
		t.Fatalf("LoadRuntimeConfig: %v", err)
	}
	expected := filepath.Join(dir, "relative-seed.json")
	if cfg.SeedConfigFile != expected {
		t.Fatalf("expected relative seed file to resolve to %q, got %q", expected, cfg.SeedConfigFile)
	}
}

func TestLoadRuntimeConfig_DemoMode(t *testing.T) {
	t.Run("server.demo_mode in TOML", func(t *testing.T) {
		dir := t.TempDir()
		tomlPath := filepath.Join(dir, "config.toml")
		contents := `[server]
demo_mode = true
`
		if err := os.WriteFile(tomlPath, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MQTT_DASHBOARD_CONFIG", tomlPath)
		t.Setenv("MQTT_DASHBOARD_DEMO_MODE", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.DemoMode {
			t.Fatal("expected DemoMode to be true from server.demo_mode in TOML")
		}
	})

	t.Run("env overrides TOML", func(t *testing.T) {
		dir := t.TempDir()
		tomlPath := filepath.Join(dir, "config.toml")
		contents := `[server]
demo_mode = true
`
		if err := os.WriteFile(tomlPath, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MQTT_DASHBOARD_CONFIG", tomlPath)
		t.Setenv("MQTT_DASHBOARD_DEMO_MODE", "false")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if cfg.DemoMode {
			t.Fatal("expected DemoMode to be false due to MQTT_DASHBOARD_DEMO_MODE=false override")
		}
	})

	t.Run("env MQTT_DASHBOARD_DEMO_MODE=true without TOML", func(t *testing.T) {
		t.Setenv("MQTT_DASHBOARD_CONFIG", "")
		t.Setenv("MQTT_DASHBOARD_DEMO_MODE", "true")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.DemoMode {
			t.Fatal("expected DemoMode to be true from MQTT_DASHBOARD_DEMO_MODE=true")
		}
	})
}

func TestLoadRuntimeConfig_MCPEnabled(t *testing.T) {
	t.Run("mcp.enabled in TOML", func(t *testing.T) {
		dir := t.TempDir()
		tomlPath := filepath.Join(dir, "config.toml")
		contents := `[mcp]
enabled = true
`
		if err := os.WriteFile(tomlPath, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MQTT_DASHBOARD_CONFIG", tomlPath)
		t.Setenv("MQTT_DASHBOARD_MCP_ENABLED", "")
		t.Setenv("MCP_ENABLED", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.MCPEnabled {
			t.Fatal("expected MCPEnabled to be true from mcp.enabled in TOML")
		}
	})

	t.Run("env overrides TOML", func(t *testing.T) {
		dir := t.TempDir()
		tomlPath := filepath.Join(dir, "config.toml")
		contents := `[mcp]
enabled = true
`
		if err := os.WriteFile(tomlPath, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MQTT_DASHBOARD_CONFIG", tomlPath)
		t.Setenv("MQTT_DASHBOARD_MCP_ENABLED", "false")
		t.Setenv("MCP_ENABLED", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if cfg.MCPEnabled {
			t.Fatal("expected MCPEnabled to be false due to MQTT_DASHBOARD_MCP_ENABLED=false override")
		}
	})

	t.Run("env MQTT_DASHBOARD_MCP_ENABLED=true without TOML", func(t *testing.T) {
		t.Setenv("MQTT_DASHBOARD_CONFIG", "")
		t.Setenv("MQTT_DASHBOARD_MCP_ENABLED", "true")
		t.Setenv("MCP_ENABLED", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.MCPEnabled {
			t.Fatal("expected MCPEnabled to be true from MQTT_DASHBOARD_MCP_ENABLED=true")
		}
	})

	t.Run("env MCP_ENABLED=true fallback", func(t *testing.T) {
		t.Setenv("MQTT_DASHBOARD_CONFIG", "")
		t.Setenv("MQTT_DASHBOARD_MCP_ENABLED", "")
		t.Setenv("MCP_ENABLED", "true")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.MCPEnabled {
			t.Fatal("expected MCPEnabled to be true from MCP_ENABLED=true")
		}
	})
}

func TestLoadRuntimeConfig_AuthAndMCPToken(t *testing.T) {
	t.Run("defaults when auth unset", func(t *testing.T) {
		t.Setenv("MQTT_DASHBOARD_CONFIG", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_USERNAME", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_PASSWORD", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_SESSION_DURATION", "")
		t.Setenv("MQTT_DASHBOARD_MCP_TOKEN", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if cfg.AuthEnabled() {
			t.Errorf("expected AuthEnabled to be false, got true")
		}
		if cfg.EffectiveMCPToken() != "" {
			t.Errorf("expected EffectiveMCPToken to be empty, got %q", cfg.EffectiveMCPToken())
		}
	})

	t.Run("auth enabled via env with default username", func(t *testing.T) {
		t.Setenv("MQTT_DASHBOARD_CONFIG", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_USERNAME", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_PASSWORD", "secret123")
		t.Setenv("MQTT_DASHBOARD_AUTH_SESSION_DURATION", "24h")
		t.Setenv("MQTT_DASHBOARD_MCP_TOKEN", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.AuthEnabled() {
			t.Errorf("expected AuthEnabled to be true")
		}
		if cfg.AuthUsername != "admin" {
			t.Errorf("expected AuthUsername to default to 'admin', got %q", cfg.AuthUsername)
		}
		if cfg.AuthPassword != "secret123" {
			t.Errorf("expected AuthPassword 'secret123', got %q", cfg.AuthPassword)
		}
		// When MCP token is unset in env, EffectiveMCPToken is empty so app uses DB token
		if cfg.EffectiveMCPToken() != "" {
			t.Errorf("expected EffectiveMCPToken to be empty, got %q", cfg.EffectiveMCPToken())
		}
	})

	t.Run("explicit MCP token via env", func(t *testing.T) {
		t.Setenv("MQTT_DASHBOARD_CONFIG", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_USERNAME", "customadmin")
		t.Setenv("MQTT_DASHBOARD_AUTH_PASSWORD", "secret123")
		t.Setenv("MQTT_DASHBOARD_MCP_TOKEN", "mcptoken456")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if cfg.AuthUsername != "customadmin" {
			t.Errorf("expected AuthUsername 'customadmin', got %q", cfg.AuthUsername)
		}
		if cfg.EffectiveMCPToken() != "mcptoken456" {
			t.Errorf("expected EffectiveMCPToken 'mcptoken456', got %q", cfg.EffectiveMCPToken())
		}
	})

	t.Run("auth configured via TOML", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "auth-config.toml")
		contents := `[auth]
username = "tomluser"
password = "tomlpassword"
session_duration = "48h"

[mcp]
token = "tomlmcp"
`
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
		t.Setenv("MQTT_DASHBOARD_CONFIG", path)
		t.Setenv("MQTT_DASHBOARD_AUTH_USERNAME", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_PASSWORD", "")
		t.Setenv("MQTT_DASHBOARD_AUTH_SESSION_DURATION", "")
		t.Setenv("MQTT_DASHBOARD_MCP_TOKEN", "")

		cfg, err := LoadRuntimeConfig()
		if err != nil {
			t.Fatalf("LoadRuntimeConfig: %v", err)
		}
		if !cfg.AuthEnabled() {
			t.Errorf("expected AuthEnabled to be true from TOML")
		}
		if cfg.AuthUsername != "tomluser" {
			t.Errorf("expected AuthUsername 'tomluser', got %q", cfg.AuthUsername)
		}
		if cfg.AuthPassword != "tomlpassword" {
			t.Errorf("expected AuthPassword 'tomlpassword', got %q", cfg.AuthPassword)
		}
		if cfg.EffectiveMCPToken() != "tomlmcp" {
			t.Errorf("expected EffectiveMCPToken 'tomlmcp', got %q", cfg.EffectiveMCPToken())
		}
	})
}

func TestDefaultDataDir_Modes(t *testing.T) {
	if got := DefaultDataDir(ModeHeadless); got != "./data" {
		t.Fatalf("DefaultDataDir(ModeHeadless) = %q, want './data'", got)
	}

	desktopDir := DefaultDataDir(ModeDesktop)
	if expectedCfgDir, err := os.UserConfigDir(); err == nil && expectedCfgDir != "" {
		want := filepath.Join(expectedCfgDir, "mqtt-dashboard")
		if desktopDir != want {
			t.Fatalf("DefaultDataDir(ModeDesktop) = %q, want %q", desktopDir, want)
		}
	} else if desktopDir != "./data" {
		t.Fatalf("DefaultDataDir(ModeDesktop) fallback = %q, want './data'", desktopDir)
	}
}

func TestLoadRuntimeConfigForMode_DesktopEnvOverride(t *testing.T) {
	t.Setenv("MQTT_DASHBOARD_CONFIG", "")
	t.Setenv("MQTT_DASHBOARD_DATA_DIR", "")

	cfg, err := LoadRuntimeConfigForMode(ModeDesktop)
	if err != nil {
		t.Fatalf("LoadRuntimeConfigForMode(ModeDesktop): %v", err)
	}
	if cfg.DataDir != DefaultDataDir(ModeDesktop) {
		t.Fatalf("DataDir = %q, want %q", cfg.DataDir, DefaultDataDir(ModeDesktop))
	}

	customDir := filepath.Join(t.TempDir(), "custom-desktop-data")
	t.Setenv("MQTT_DASHBOARD_DATA_DIR", customDir)
	cfg, err = LoadRuntimeConfigForMode(ModeDesktop)
	if err != nil {
		t.Fatalf("LoadRuntimeConfigForMode with env override: %v", err)
	}
	if cfg.DataDir != customDir {
		t.Fatalf("DataDir override = %q, want %q", cfg.DataDir, customDir)
	}
}


