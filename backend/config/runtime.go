package config

import (
	"fmt"
	"net"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/pelletier/go-toml/v2"
)

// RuntimeConfig controls how the HTTP service runs. Values are resolved in
// this order: built-in defaults, optional TOML file, then environment
// variables. The defaults preserve the application's historical behaviour.
type RuntimeConfig struct {
	HTTPAddr            string
	BasePath            string
	DataDir             string
	SeedConfigFile      string
	LogLevel            string
	DemoMode            bool
	MCPEnabled          bool
	AuthUsername        string
	AuthPassword        string
	AuthSessionDuration time.Duration
	MCPToken            string
}

// AuthEnabled returns true if web authentication is configured.
func (c *RuntimeConfig) AuthEnabled() bool {
	return c.AuthPassword != ""
}

// EffectiveMCPToken returns the token explicitly configured for MCP authentication,
// or empty if the application should use/generate a persistent database token.
func (c *RuntimeConfig) EffectiveMCPToken() string {
	return c.MCPToken
}

type runtimeConfigFile struct {
	Server struct {
		HTTPAddr string `toml:"http_addr"`
		BasePath string `toml:"base_path"`
		DemoMode *bool  `toml:"demo_mode"`
	} `toml:"server"`
	Storage struct {
		DataDir string `toml:"data_dir"`
	} `toml:"storage"`
	Logging struct {
		Level string `toml:"level"`
	} `toml:"logging"`
	Seed struct {
		File string `toml:"file"`
	} `toml:"seed"`
	MCP struct {
		Enabled *bool  `toml:"enabled"`
		Token   string `toml:"token"`
	} `toml:"mcp"`
	Auth struct {
		Username        string `toml:"username"`
		Password        string `toml:"password"`
		SessionDuration string `toml:"session_duration"`
	} `toml:"auth"`
}

// AppMode identifies whether the process is running as a headless HTTP server
// or as a native desktop application, affecting default data directory resolution.
type AppMode string

const (
	ModeHeadless AppMode = "headless"
	ModeDesktop  AppMode = "desktop"
)

// DefaultDataDir returns the default storage directory for the given app mode.
// Headless/server mode preserves the historical "./data" relative path; desktop
// mode resolves the OS-standard user configuration directory via os.UserConfigDir.
func DefaultDataDir(mode AppMode) string {
	if mode == ModeDesktop {
		if dir, err := os.UserConfigDir(); err == nil && dir != "" {
			return filepath.Join(dir, "mqtt-dashboard")
		}
	}
	return "./data"
}

// LoadRuntimeConfig resolves process configuration for headless/server mode.
// MQTT_DASHBOARD_CONFIG, if set, must name a valid TOML file. An explicitly
// requested file is never silently ignored because that can expose the service
// unexpectedly.
func LoadRuntimeConfig() (RuntimeConfig, error) {
	return LoadRuntimeConfigForMode(ModeHeadless)
}

// LoadRuntimeConfigForMode resolves process configuration using the default
// data directory appropriate for mode (overridable via TOML or environment).
func LoadRuntimeConfigForMode(mode AppMode) (RuntimeConfig, error) {
	cfg := RuntimeConfig{
		HTTPAddr:            ":8080",
		BasePath:            "/",
		DataDir:             DefaultDataDir(mode),
		LogLevel:            "info",
		AuthSessionDuration: 7 * 24 * time.Hour,
	}

	if file := os.Getenv("MQTT_DASHBOARD_CONFIG"); file != "" {
		data, err := os.ReadFile(file)
		if err != nil {
			return RuntimeConfig{}, fmt.Errorf("read MQTT_DASHBOARD_CONFIG %q: %w", file, err)
		}
		var fromFile runtimeConfigFile
		if err := toml.Unmarshal(data, &fromFile); err != nil {
			return RuntimeConfig{}, fmt.Errorf("parse MQTT_DASHBOARD_CONFIG %q: %w", file, err)
		}
		applyRuntimeFile(&cfg, fromFile, file)
	}

	applyEnv(&cfg)
	if err := validateRuntimeConfig(&cfg); err != nil {
		return RuntimeConfig{}, err
	}
	return cfg, nil
}

func applyRuntimeFile(cfg *RuntimeConfig, fromFile runtimeConfigFile, tomlPath string) {
	if fromFile.Server.HTTPAddr != "" {
		cfg.HTTPAddr = fromFile.Server.HTTPAddr
	}
	if fromFile.Server.BasePath != "" {
		cfg.BasePath = fromFile.Server.BasePath
	}
	if fromFile.Server.DemoMode != nil {
		cfg.DemoMode = *fromFile.Server.DemoMode
	}
	if fromFile.Storage.DataDir != "" {
		cfg.DataDir = fromFile.Storage.DataDir
	}
	if fromFile.Logging.Level != "" {
		cfg.LogLevel = fromFile.Logging.Level
	}
	if fromFile.Seed.File != "" {
		seedPath := fromFile.Seed.File
		if !filepath.IsAbs(seedPath) && tomlPath != "" {
			seedPath = filepath.Join(filepath.Dir(tomlPath), seedPath)
		}
		cfg.SeedConfigFile = seedPath
	}
	if fromFile.MCP.Enabled != nil {
		cfg.MCPEnabled = *fromFile.MCP.Enabled
	}
	if fromFile.MCP.Token != "" {
		cfg.MCPToken = fromFile.MCP.Token
	}
	if fromFile.Auth.Username != "" {
		cfg.AuthUsername = fromFile.Auth.Username
	}
	if fromFile.Auth.Password != "" {
		cfg.AuthPassword = fromFile.Auth.Password
	}
	if fromFile.Auth.SessionDuration != "" {
		if d, err := time.ParseDuration(fromFile.Auth.SessionDuration); err == nil && d > 0 {
			cfg.AuthSessionDuration = d
		}
	}
}

func applyEnv(cfg *RuntimeConfig) {
	if value := os.Getenv("MQTT_DASHBOARD_HTTP_ADDR"); value != "" {
		cfg.HTTPAddr = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_BASE_PATH"); value != "" {
		cfg.BasePath = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_DATA_DIR"); value != "" {
		cfg.DataDir = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_SEED_FILE"); value != "" {
		cfg.SeedConfigFile = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_LOG_LEVEL"); value != "" {
		cfg.LogLevel = value
	} else if value := os.Getenv("LOG_LEVEL"); value != "" {
		cfg.LogLevel = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_DEMO_MODE"); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			cfg.DemoMode = b
		}
	}
	if value := os.Getenv("MQTT_DASHBOARD_MCP_ENABLED"); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			cfg.MCPEnabled = b
		}
	} else if value := os.Getenv("MCP_ENABLED"); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			cfg.MCPEnabled = b
		}
	}
	if value := os.Getenv("MQTT_DASHBOARD_AUTH_USERNAME"); value != "" {
		cfg.AuthUsername = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_AUTH_PASSWORD"); value != "" {
		cfg.AuthPassword = value
	}
	if value := os.Getenv("MQTT_DASHBOARD_AUTH_SESSION_DURATION"); value != "" {
		if d, err := time.ParseDuration(value); err == nil && d > 0 {
			cfg.AuthSessionDuration = d
		}
	}
	if value := os.Getenv("MQTT_DASHBOARD_MCP_TOKEN"); value != "" {
		cfg.MCPToken = value
	}
}

func validateRuntimeConfig(cfg *RuntimeConfig) error {
	if _, _, err := net.SplitHostPort(cfg.HTTPAddr); err != nil {
		return fmt.Errorf("invalid HTTP address %q: %w", cfg.HTTPAddr, err)
	}
	if cfg.DataDir == "" {
		return fmt.Errorf("data directory must not be empty")
	}
	basePath, err := normalizeBasePath(cfg.BasePath)
	if err != nil {
		return err
	}
	cfg.BasePath = basePath

	if cfg.AuthEnabled() && cfg.AuthUsername == "" {
		cfg.AuthUsername = "admin"
	}
	if cfg.AuthSessionDuration <= 0 {
		cfg.AuthSessionDuration = 7 * 24 * time.Hour
	}

	return nil
}

func normalizeBasePath(value string) (string, error) {
	if value == "" || value == "/" {
		return "/", nil
	}
	if !strings.HasPrefix(value, "/") || strings.ContainsAny(value, "?#\"'<>\t\r\n ") {
		return "", fmt.Errorf("base path must be an absolute URL path, got %q", value)
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == ".." {
			return "", fmt.Errorf("base path must not contain '..', got %q", value)
		}
	}
	cleaned := path.Clean(value)
	if cleaned == "." || cleaned == "/" {
		return "/", nil
	}
	return strings.TrimSuffix(cleaned, "/") + "/", nil
}
