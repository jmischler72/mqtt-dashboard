//go:build !desktop

package main

import (
	"context"
	"log/slog"
	"os"

	"mqtt-dashboard/config"
)

func runApp() {
	runtimeConfig, err := config.LoadRuntimeConfigForMode(config.ModeHeadless)
	if err != nil {
		slog.Error("load runtime config", "err", err)
		os.Exit(1)
	}
	configureLogging(runtimeConfig.LogLevel)

	frontendFS, err := loadEmbeddedFrontend()
	if err != nil {
		slog.Error("embed dist", "err", err)
		os.Exit(1)
	}

	core, err := NewAppCore(runtimeConfig, frontendFS, version)
	if err != nil {
		slog.Error("init app core", "err", err)
		os.Exit(1)
	}
	defer core.Close()

	if len(os.Args) > 1 && (os.Args[1] == "mcp" || os.Args[1] == "--mcp-stdio") {
		if err := core.ServeMCPStdio(context.Background()); err != nil {
			slog.Error("mcp stdio server", "err", err)
			os.Exit(1)
		}
		return
	}

	if err := runHTTPServer(core); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
}
