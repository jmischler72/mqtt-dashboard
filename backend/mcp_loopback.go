package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"mqtt-dashboard/mcp"
)

// LoopbackMCPServer manages an on-demand 127.0.0.1 HTTP listener that exposes
// ONLY the MCP routes (/mcp, /mcp/sse, /mcp/messages) while MCP is enabled in
// desktop mode. When MCP is disabled, the listener is stopped so the desktop
// app keeps zero open ports.
type LoopbackMCPServer struct {
	mu            sync.Mutex
	preferredAddr string
	mcpServer     *mcp.Server
	handler       http.Handler
	srv           *http.Server
	boundAddr     string
}

func resolveLoopbackMCPAddr(httpAddr string) string {
	_, port, err := net.SplitHostPort(httpAddr)
	if err != nil {
		port = strings.TrimPrefix(httpAddr, ":")
	}
	if port == "" {
		port = "8080"
	}
	return net.JoinHostPort("127.0.0.1", port)
}

func NewLoopbackMCPServer(httpAddr string, mcpServer *mcp.Server) *LoopbackMCPServer {
	r := chi.NewRouter()
	r.Use(corsMiddleware)
	mcpServer.MountRoutes(r)

	return &LoopbackMCPServer{
		preferredAddr: resolveLoopbackMCPAddr(httpAddr),
		mcpServer:     mcpServer,
		handler:       r,
	}
}

// Start binds 127.0.0.1:<preferredPort> (falling back to an OS-assigned
// loopback port if occupied) and begins serving MCP routes. Idempotent.
func (s *LoopbackMCPServer) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.srv != nil {
		return nil
	}

	ln, err := net.Listen("tcp", s.preferredAddr)
	if err != nil {
		slog.Warn("preferred desktop MCP port busy, falling back to ephemeral loopback port", "addr", s.preferredAddr, "err", err)
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return fmt.Errorf("listen loopback mcp: %w", err)
		}
	}

	srv := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: 10 * time.Second,
	}
	s.srv = srv
	s.boundAddr = ln.Addr().String()

	slog.Info("desktop loopback MCP server started", "url", "http://"+s.boundAddr+"/mcp")
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("desktop loopback MCP server error", "err", err)
		}
	}()
	return nil
}

// Stop gracefully closes the loopback HTTP listener and active SSE sessions.
func (s *LoopbackMCPServer) Stop() {
	s.mu.Lock()
	srv := s.srv
	s.srv = nil
	s.boundAddr = ""
	s.mu.Unlock()

	if srv == nil {
		return
	}
	if s.mcpServer != nil {
		s.mcpServer.CloseAllSessions()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		_ = srv.Close()
	}
	slog.Info("desktop loopback MCP server stopped")
}

// Running reports whether the loopback MCP listener is currently active.
func (s *LoopbackMCPServer) Running() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.srv != nil
}

// URL returns the active loopback MCP endpoint URL when running, or the
// preferred preview URL (e.g. http://127.0.0.1:8080/mcp) when stopped.
func (s *LoopbackMCPServer) URL() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.boundAddr != "" {
		return "http://" + s.boundAddr + "/mcp"
	}
	return "http://" + s.preferredAddr + "/mcp"
}
