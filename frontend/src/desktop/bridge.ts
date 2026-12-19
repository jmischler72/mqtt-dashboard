import type { WailsSocket } from "@wailsio/runtime";

export interface FileReadResult {
  cancelled: boolean;
  filename: string;
  content: string;
}

export interface DesktopInfo {
  data_dir: string;
  version: string;
  platform: string;
  mcp_url: string;
  mcp_running: boolean;
}

type WailsRuntimeModule = typeof import("@wailsio/runtime");
let runtimePromise: Promise<WailsRuntimeModule> | null = null;

function loadWailsRuntime(): Promise<WailsRuntimeModule> {
  if (!runtimePromise) {
    runtimePromise = import("@wailsio/runtime");
  }
  return runtimePromise;
}

/**
 * Returns true when running inside a native Wails v3 desktop WebView
 * (Windows WebView2, macOS WKWebView, or Linux WebKitGTK).
 */
export function isWailsDesktop(): boolean {
  if (typeof window === "undefined") return false;
  const w = window as unknown as {
    _wails?: unknown;
    chrome?: { webview?: { postMessage?: unknown } };
    webkit?: { messageHandlers?: { external?: { postMessage?: unknown } } };
  };
  return Boolean(
    w._wails ||
      w.chrome?.webview?.postMessage ||
      w.webkit?.messageHandlers?.external?.postMessage ||
      window.location.protocol === "wails:" ||
      window.location.hostname === "wails.localhost",
  );
}

/**
 * Opens a named Wails v3 Stream (`app.HandleStream`) for zero-port full-duplex
 * communication using the same WebSocket-shaped API.
 */
export async function openWailsStream(
  name: string,
): Promise<WailsSocket | WebSocket> {
  const { Stream } = await loadWailsRuntime();
  return Stream(name);
}

export const desktopBridge = {
  async openTextFile(options: {
    title: string;
    filterName: string;
    filterPattern: string;
  }): Promise<FileReadResult> {
    const { Call } = await loadWailsRuntime();
    return Call.ByName(
      "main.DesktopService.OpenTextFile",
      options.title,
      options.filterName,
      options.filterPattern,
    ) as Promise<FileReadResult>;
  },

  async saveTextFile(options: {
    title: string;
    defaultFilename: string;
    filterName: string;
    filterPattern: string;
    content: string;
  }): Promise<boolean> {
    const { Call } = await loadWailsRuntime();
    return Call.ByName(
      "main.DesktopService.SaveTextFile",
      options.title,
      options.defaultFilename,
      options.filterName,
      options.filterPattern,
      options.content,
    ) as Promise<boolean>;
  },

  async getDesktopInfo(): Promise<DesktopInfo> {
    const { Call } = await loadWailsRuntime();
    return Call.ByName(
      "main.DesktopService.GetDesktopInfo",
    ) as Promise<DesktopInfo>;
  },

  async openExternalURL(url: string): Promise<void> {
    const { Call } = await loadWailsRuntime();
    await Call.ByName("main.DesktopService.OpenExternalURL", url);
  },
};
