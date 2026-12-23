import type { Condition } from "../components/panels/logicUtils";
import { appPath } from "../runtime";

// Thin wrapper around fetch for API calls.
async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(appPath(path), {
    headers: { "Content-Type": "application/json", ...options?.headers },
    ...options,
  });
  if (!res.ok) {
    if (res.status === 401 && !path.startsWith("/api/auth/")) {
      window.dispatchEvent(new CustomEvent("mqtt:unauthorized"));
    }
    const text = await res.text();
    throw new Error(text || `HTTP ${res.status}`);
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

export interface UserProperty {
  key: string;
  value: string;
}

export interface MessageProperties {
  content_type?: string;
  payload_format?: number; // 0 = bytes, 1 = UTF-8 text
  message_expiry?: number; // TTL in seconds
  response_topic?: string;
  correlation_data?: string;
  user_properties?: UserProperty[];
}

export interface AutomationItem {
  panel_id: string;
  panel_title: string;
  panel_type: string;
  dashboard_id: string;
  dashboard_name: string;
  broker_id: string;
  broker_name: string;
  enabled: boolean;
  target_topic: string;
  source_topic?: string;
  payload?: string;
  qos: number;
  retain: boolean;
  trigger_type: string; // "schedule" | "event" | "manual"
  trigger_summary: string;
  trigger_detail: string;
  conditions?: Condition[];
  next_run?: string;
  last_run?: string;
  run_count?: number;
  status_detail?: string;
}

export const api = {
  get: <T>(path: string) => request<T>(path),
  post: <T>(path: string, body: unknown) =>
    request<T>(path, { method: "POST", body: JSON.stringify(body) }),
  put: <T>(path: string, body: unknown) =>
    request<T>(path, { method: "PUT", body: JSON.stringify(body) }),
  patch: <T>(path: string, body: unknown) =>
    request<T>(path, { method: "PATCH", body: JSON.stringify(body) }),
  delete: <T>(path: string) => request<T>(path, { method: "DELETE" }),
  getAutomations: (enabledOnly = false) =>
    request<AutomationItem[]>(
      `/api/automations${enabledOnly ? "?enabled=true" : ""}`,
    ),
  toggleAutomation: (panelId: string, enabled: boolean) =>
    request<{ enabled: boolean }>(
      `/api/automations/${encodeURIComponent(panelId)}/toggle`,
      {
        method: "PUT",
        body: JSON.stringify({ enabled }),
      },
    ),
  getExplorerTree: (brokerId: string) =>
    request<string[]>(
      `/api/explorer/tree?broker_id=${encodeURIComponent(brokerId)}`,
    ),
  getExplorerHistory: (brokerId: string, topic: string, limit?: number) =>
    request<
      Array<{
        id: number;
        broker_id: string;
        topic: string;
        payload: string;
        timestamp: string;
        qos?: number;
        retained?: boolean;
        source_panel_id?: string;
        source_panel_title?: string;
        source_dashboard_id?: string;
        properties?: MessageProperties;
      }>
    >(
      `/api/explorer/history?broker_id=${encodeURIComponent(brokerId)}&topic=${encodeURIComponent(topic)}${limit !== undefined ? `&limit=${limit}` : ""}`,
    ),
  getActivity: (
    brokerId: string,
    topic: string,
    rangeSeconds: number,
    buckets = 60,
  ) =>
    request<{
      bucket_seconds: number;
      buckets: { ts: number; count: number; bytes: number }[];
      total: number;
      total_bytes: number;
      topics: { topic: string; count: number; last_seen: string }[];
    }>(
      `/api/explorer/activity?broker_id=${encodeURIComponent(brokerId)}&topic=${encodeURIComponent(topic)}&range_seconds=${rangeSeconds}&buckets=${buckets}`,
    ),
  getHistorySize: () => request<{ size_bytes: number }>("/api/history/size"),
  clearHistory: () => request<void>("/api/history", { method: "DELETE" }),
  getBrokerInfo: (brokerId: string) =>
    request<{
      version: string;
      uptime: number;
      clients_connected: number;
      messages_sent: number;
      messages_received: number;
      messages_5m_sent: number;
      messages_5m_received: number;
      memory_used: number;
      memory_max: number;
      updated_at: string;
    }>(`/api/brokers/${encodeURIComponent(brokerId)}/info`),
  getImagePresets: () =>
    request<Array<{ name: string; url: string }>>("/api/images/presets"),
  uploadImage: async (file: File) => {
    const form = new FormData();
    form.append("file", file);
    const res = await fetch(appPath("/api/images"), {
      method: "POST",
      body: form,
    });
    if (!res.ok) {
      const text = await res.text();
      throw new Error(text || `HTTP ${res.status}`);
    }
    return res.json() as Promise<{ name: string; url: string }>;
  },
  login: (username: string, password: string) =>
    request<{ success: boolean; username: string }>("/api/auth/login", {
      method: "POST",
      body: JSON.stringify({ username, password }),
    }),
  logout: () =>
    request<{ success: boolean }>("/api/auth/logout", {
      method: "POST",
    }),
  getAuthStatus: () =>
    request<{
      auth_enabled: boolean;
      authenticated: boolean;
      username: string | null;
    }>("/api/auth/status"),
};
