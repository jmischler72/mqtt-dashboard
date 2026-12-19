//go:build desktop

package main

import (
	"io/fs"
	"log/slog"
	"os"

	"mqtt-dashboard/config"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// streamConnAdapter adapts Wails v3's *application.StreamConn to ws.FrameConn.
type streamConnAdapter struct {
	conn *application.StreamConn
}

func (a streamConnAdapter) ReadFrame() ([]byte, error) {
	return a.conn.Receive()
}

func (a streamConnAdapter) WriteFrame(data []byte) error {
	return a.conn.Send(data)
}

func (a streamConnAdapter) Close() error {
	return a.conn.Close()
}

func runApp() {
	runtimeConfig, err := config.LoadRuntimeConfigForMode(config.ModeDesktop)
	if err != nil {
		slog.Error("load runtime config", "err", err)
		os.Exit(1)
	}
	configureLogging(runtimeConfig.LogLevel)

	var frontendFS fs.FS
	if os.Getenv("FRONTEND_DEVSERVER_URL") != "" {
		frontendFS, err = loadEmbeddedFrontend()
	} else {
		frontendFS, err = fs.Sub(embeddedFiles, "dist")
	}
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

	core.EnableLoopbackMCP()

	desktopService := NewDesktopService(core)

	app := application.New(application.Options{
		Name:        "MQTT Dashboard",
		Description: "Lightweight MQTT dashboard and topic explorer",
		Services: []application.Service{
			application.NewService(desktopService),
		},
		Assets: application.AssetOptions{
			Handler: core.Handler(),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		OnShutdown: func() {
			core.Close()
		},
	})
	desktopService.setApp(app)

	// Zero-port full-duplex MQTT streaming via Wails v3 Streams.
	app.HandleStream("ws", func(c *application.StreamConn) {
		core.WSHub().ServeFrames(streamConnAdapter{conn: c})
	})

	mainWindow := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      "main",
		Title:     "MQTT Dashboard",
		Width:     1280,
		Height:    820,
		MinWidth:  420,
		MinHeight: 540,
		URL:       "/",
	})
	desktopService.setWindow(mainWindow)

	slog.Info("desktop app starting", "version", version, "data_dir", runtimeConfig.DataDir)
	if err := app.Run(); err != nil {
		slog.Error("desktop app exited with error", "err", err)
		os.Exit(1)
	}
}
