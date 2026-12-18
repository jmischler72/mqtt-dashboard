//go:build desktop

package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// FileReadResult is returned by DesktopService.OpenTextFile to the frontend.
type FileReadResult struct {
	Cancelled bool   `json:"cancelled"`
	Filename  string `json:"filename"`
	Content   string `json:"content"`
}

// DesktopInfo exposes desktop-specific runtime metadata to the Settings UI.
type DesktopInfo struct {
	DataDir    string `json:"data_dir"`
	Version    string `json:"version"`
	Platform   string `json:"platform"`
	MCPURL     string `json:"mcp_url"`
	MCPRunning bool   `json:"mcp_running"`
}

// DesktopService exposes native desktop OS capabilities (file pickers, external
// browser links, and runtime metadata) to the frontend via Wails v3 bindings.
type DesktopService struct {
	app    *application.App
	window application.Window
	core   *AppCore
}

func NewDesktopService(core *AppCore) *DesktopService {
	return &DesktopService{core: core}
}

func (s *DesktopService) setApp(app *application.App) {
	s.app = app
}

func (s *DesktopService) setWindow(win application.Window) {
	s.window = win
}

func isDialogCancelled(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "cancel")
}

const maxImportFileBytes = 16 << 20 // 16 MiB safety cap for JSON/PEM text files

// OpenTextFile opens a native OS file picker and returns the selected UTF-8 file contents.
func (s *DesktopService) OpenTextFile(title, filterName, filterPattern string) (FileReadResult, error) {
	if s.app == nil {
		return FileReadResult{Cancelled: true}, fmt.Errorf("desktop app not initialized")
	}
	dlg := s.app.Dialog.OpenFile().SetTitle(title)
	if s.window != nil {
		dlg.AttachToWindow(s.window)
	}
	if filterName != "" && filterPattern != "" {
		dlg.AddFilter(filterName, filterPattern)
	}
	dlg.AddFilter("All Files", "*.*")

	selectedPath, err := dlg.PromptForSingleSelection()
	if err != nil {
		if isDialogCancelled(err) {
			return FileReadResult{Cancelled: true}, nil
		}
		return FileReadResult{Cancelled: true}, err
	}
	if selectedPath == "" {
		return FileReadResult{Cancelled: true}, nil
	}
	info, err := os.Stat(selectedPath)
	if err != nil {
		return FileReadResult{}, fmt.Errorf("stat file: %w", err)
	}
	if info.Size() > maxImportFileBytes {
		return FileReadResult{}, fmt.Errorf("file is too large (%d bytes, max %d bytes)", info.Size(), maxImportFileBytes)
	}
	data, err := os.ReadFile(selectedPath)
	if err != nil {
		return FileReadResult{}, fmt.Errorf("read file: %w", err)
	}
	return FileReadResult{
		Cancelled: false,
		Filename:  filepath.Base(selectedPath),
		Content:   string(data),
	}, nil
}

// SaveTextFile opens a native OS save dialog and writes content to the selected path.
func (s *DesktopService) SaveTextFile(title, defaultFilename, filterName, filterPattern, content string) (bool, error) {
	if s.app == nil {
		return false, fmt.Errorf("desktop app not initialized")
	}
	var filters []application.FileFilter
	if filterName != "" && filterPattern != "" {
		filters = append(filters, application.FileFilter{
			DisplayName: filterName,
			Pattern:     filterPattern,
		})
	}
	filters = append(filters, application.FileFilter{
		DisplayName: "All Files",
		Pattern:     "*.*",
	})

	dlg := s.app.Dialog.SaveFile()
	dlg.SetOptions(&application.SaveFileDialogOptions{
		Title:    title,
		Message:  title,
		Filename: defaultFilename,
		Filters:  filters,
		Window:   s.window,
	})

	targetPath, err := dlg.PromptForSingleSelection()
	if err != nil {
		if isDialogCancelled(err) {
			return false, nil
		}
		return false, err
	}
	if targetPath == "" {
		return false, nil
	}
	if err := os.WriteFile(targetPath, []byte(content), 0o600); err != nil {
		return false, fmt.Errorf("write file: %w", err)
	}
	return true, nil
}

// GetDesktopInfo returns metadata about the running desktop environment.
func (s *DesktopService) GetDesktopInfo() DesktopInfo {
	return DesktopInfo{
		DataDir:    s.core.Config().DataDir,
		Version:    s.core.version,
		Platform:   runtime.GOOS,
		MCPURL:     s.core.LoopbackMCPURL(),
		MCPRunning: s.core.LoopbackMCPRunning(),
	}
}

// OpenExternalURL opens an http(s) URL in the user's default system browser.
func (s *DesktopService) OpenExternalURL(rawURL string) error {
	if s.app == nil {
		return fmt.Errorf("desktop app not initialized")
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return fmt.Errorf("unsupported URL scheme")
	}
	return s.app.Browser.OpenURL(parsed.String())
}
