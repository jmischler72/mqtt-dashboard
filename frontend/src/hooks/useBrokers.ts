import { useEffect, useRef, useState } from "react";
import { api } from "../api/client";

export type MQTTProtocolVersion = "auto" | "5.0" | "3.1.1";

export interface BrokerStatus {
  id: string;
  name: string;
  is_enabled: boolean;
  status: string;
  status_error?: string;
  protocol_version?: MQTTProtocolVersion;
  negotiated_version?: string;
}

export interface Broker {
  id: string;
  name: string;
  host: string;
  port: number;
  client_id: string;
  username: string;
  is_enabled: boolean;
  sort_order: number;
  status?: string;
  // Protocol version ("auto" | "5.0" | "3.1.1") and negotiated runtime version ("5.0" | "3.1.1")
  protocol_version?: MQTTProtocolVersion;
  negotiated_version?: string;
  // Authentication
  auth_mode: string; // "none" | "password" | "certificate"
  // TLS
  tls_enabled: boolean;
  tls_skip_verify: boolean;
  // Presence flags (server never sends cert content)
  has_ca_cert: boolean;
  has_client_cert: boolean;
  // Runtime
  status_error?: string;
}

/** Polls /api/brokers/status every 3 seconds. */
export function useBrokerStatuses() {
  const [statuses, setStatuses] = useState<BrokerStatus[]>([]);
  const pollRef = useRef<ReturnType<typeof setInterval> | null>(null);

  useEffect(() => {
    const poll = () =>
      api
        .get<BrokerStatus[]>("/api/brokers/status")
        .then(setStatuses)
        .catch(() => {});

    poll();
    pollRef.current = setInterval(poll, 3000);
    return () => {
      if (pollRef.current) clearInterval(pollRef.current);
    };
  }, []);

  return statuses;
}
