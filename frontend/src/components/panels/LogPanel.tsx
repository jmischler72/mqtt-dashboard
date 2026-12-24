import {
  memo,
  useEffect,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
} from "react";
import {
  MdAccessTime,
  MdCheck,
  MdContentCopy,
  MdExpandLess,
  MdExpandMore,
  MdListAlt,
} from "react-icons/md";
import { RiExternalLinkLine } from "react-icons/ri";
import { Link } from "react-router-dom";
import { api, type MessageProperties } from "../../api/client";
import type { BrokerStatus } from "../../hooks/useBrokers";
import { useWebSocket } from "../../hooks/useWebSocket";
import {
  BrokerTopicCard,
  brokerPresence,
  brokerRules,
  ChoiceCards,
  ConfigCard,
  ConfigGroup,
  defaultBrokerId,
  FieldRow,
  PanelConfigModal,
  SwitchRow,
  topicRules,
  useConfigValidation,
} from "./config";

interface LogMessage {
  receivedAt: string;
  topic: string;
  payload: string;
  qos?: number;
  retained?: boolean;
  historical?: boolean;
  sourcePanelId?: string;
  sourcePanelTitle?: string;
  sourceDashboardId?: string;
  properties?: MessageProperties;
}

export type LogDateFormat = "time" | "full";

export interface LogConfig {
  topics?: string;
  maxMessages?: number;
  dateFormat?: LogDateFormat;
  showQos?: boolean;
  showRetained?: boolean;
  showSource?: boolean;
}

interface ModalProps {
  config: LogConfig;
  brokerId: string;
  brokerStatuses: BrokerStatus[];
  onSave: (cfg: LogConfig, brokerId: string) => void;
  onClose: () => void;
  onPickTopic?: (data: {
    currentTopic: string;
    selectedBrokerId: string;
    draftConfig?: LogConfig;
  }) => void;
  initialTopic?: string;
  initialBrokerId?: string;
}

export function LogConfigModal({
  config,
  brokerId,
  brokerStatuses,
  onSave,
  onClose,
  onPickTopic,
  initialTopic,
  initialBrokerId,
}: ModalProps) {
  const fallbackBroker = defaultBrokerId(brokerStatuses);
  const [topics, setTopics] = useState(initialTopic ?? config.topics ?? "");
  const [maxMessages, setMaxMessages] = useState(
    String(config.maxMessages ?? 200),
  );
  const [dateFormat, setDateFormat] = useState<LogDateFormat>(
    config.dateFormat ?? "full",
  );
  const [showQos, setShowQos] = useState(config.showQos ?? true);
  const [showRetained, setShowRetained] = useState(config.showRetained ?? true);
  const [showSource, setShowSource] = useState(config.showSource ?? true);
  const [selectedBrokerId, setSelectedBrokerId] = useState(
    initialBrokerId || brokerId || fallbackBroker,
  );

  const rowsNum = Number(maxMessages);

  const { fieldErrors, blockerReason } = useConfigValidation([
    ...brokerRules(brokerStatuses.length),
    ...topicRules({ field: "topic", topic: topics, allowWildcards: true }),
    {
      field: "rows",
      when: !Number.isFinite(rowsNum) || rowsNum < 1 || rowsNum > 1000,
      message: "Rows must be a number between 1 and 1000.",
    },
  ]);

  const draft = (): LogConfig => ({
    topics,
    // A half-typed or cleared box comes back as it was left, not as the text
    // `NaN` for the user to clear again.
    maxMessages: Number.isFinite(rowsNum) ? rowsNum : config.maxMessages,
    dateFormat,
    showQos,
    showRetained,
    showSource,
  });

  return (
    <PanelConfigModal
      icon={MdListAlt}
      title="Log Configuration"
      brokerStatus={brokerPresence(brokerStatuses, selectedBrokerId)}
      blockerReason={blockerReason}
      onCancel={onClose}
      onSave={() => onSave(draft(), selectedBrokerId || fallbackBroker)}
    >
      <ConfigGroup heading="Read">
        <BrokerTopicCard
          brokers={brokerStatuses}
          brokerId={selectedBrokerId}
          onBrokerChange={setSelectedBrokerId}
          topic={topics}
          onTopicChange={(next) => {
            setTopics(next);
          }}
          topicPlaceholder="sensors/#, home/+/status"
          topicError={fieldErrors.topic}
          help="Comma-separate several topics. Read-only, so wildcards (+ and #) are fine."
          onExplore={
            onPickTopic
              ? () =>
                  onPickTopic({
                    currentTopic: "",
                    selectedBrokerId,
                    draftConfig: draft(),
                  })
              : undefined
          }
        />
      </ConfigGroup>

      <ConfigGroup heading="Appearance">
        <ConfigCard title="Line style">
          <ChoiceCards<LogDateFormat>
            value={dateFormat}
            onChange={setDateFormat}
            options={[
              {
                id: "time",
                label: "Time only",
                preview: (
                  <LinePreview
                    stamp="14:32:07"
                    showQos={showQos}
                    showRetained={showRetained}
                    showSource={showSource}
                  />
                ),
              },
              {
                id: "full",
                label: "Full date",
                preview: (
                  <LinePreview
                    stamp="2026-08-31 14:32:07"
                    showQos={showQos}
                    showRetained={showRetained}
                    showSource={showSource}
                  />
                ),
              },
            ]}
          />
          <SwitchRow
            name="Publisher panel badge"
            note="Show origin panel link"
            on={showSource}
            onToggle={setShowSource}
          />
          <SwitchRow
            name="QoS badge"
            note="Show delivery level"
            on={showQos}
            onToggle={setShowQos}
          />
          <SwitchRow
            name="Retain badge"
            note="Show retain indicator"
            on={showRetained}
            onToggle={setShowRetained}
          />
        </ConfigCard>

        <ConfigCard>
          <FieldRow
            label="Rows"
            invalid={Boolean(fieldErrors.rows)}
            help={fieldErrors.rows ?? "Max lines to retain"}
          >
            <input
              className={`input input-bordered w-full min-w-0 h-8 min-h-8 font-mono text-xs ${
                fieldErrors.rows ? "input-warning" : ""
              }`}
              inputMode="numeric"
              value={maxMessages}
              onChange={(e) => {
                setMaxMessages(e.target.value);
              }}
            />
          </FieldRow>
        </ConfigCard>
      </ConfigGroup>
    </PanelConfigModal>
  );
}

/** A log line drawn with the badges and stamp the user has actually picked. */
function LinePreview({
  stamp,
  showQos,
  showRetained,
  showSource,
}: {
  stamp: string;
  showQos: boolean;
  showRetained: boolean;
  showSource?: boolean;
}) {
  return (
    <div className="w-full px-1 font-mono text-[9px] leading-relaxed text-left truncate flex items-center gap-1">
      <span className="opacity-60">[{stamp}]</span>{" "}
      <span className="text-accent">my-topic</span>
      {showSource && (
        <span className="badge badge-xs badge-info font-normal gap-0.5">
          <RiExternalLinkLine className="w-2 h-2" />
          Switch
        </span>
      )}
      {showQos && <span className="opacity-60"> Q0</span>}
      {showRetained && <span className="text-warning"> R</span>}
      <span>21.4</span>
    </div>
  );
}

/** The stamp at the head of a line, in the format the panel is configured for. */
function formatTimestamp(date: Date, format: LogDateFormat) {
  const pad2 = (n: number) => String(n).padStart(2, "0");
  if (format === "full") {
    return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
  }
  return date.toLocaleTimeString();
}

function normalizeTimestamp(value: string | undefined): string {
  if (!value) {
    return new Date().toISOString();
  }
  const parsed = new Date(value);
  if (Number.isNaN(parsed.getTime())) {
    return new Date().toISOString();
  }
  return parsed.toISOString();
}

function hasMessageProperties(props?: MessageProperties): boolean {
  if (!props) return false;
  return Boolean(
    props.content_type ||
      props.payload_format !== undefined ||
      props.message_expiry !== undefined ||
      props.response_topic ||
      props.correlation_data ||
      (props.user_properties && props.user_properties.length > 0),
  );
}

function isJsonContentType(contentType?: string): boolean {
  if (!contentType) return false;
  const base = contentType.split(";")[0].trim().toLowerCase();
  return base === "application/json" || base.endsWith("+json");
}

function shortContentTypeLabel(contentType: string): string {
  const base = contentType.split(";")[0].trim().toLowerCase();
  if (base === "application/json" || base.endsWith("+json")) return "JSON";
  if (base === "text/plain") return "TEXT";
  if (base === "application/octet-stream") return "BIN";
  const slash = base.indexOf("/");
  return slash >= 0 ? base.slice(slash + 1).toUpperCase() : base.toUpperCase();
}

function formatTtlSeconds(seconds: number): string {
  if (seconds <= 0) return "expired";
  if (seconds < 60) return `${seconds}s`;
  if (seconds < 3600) {
    const m = Math.floor(seconds / 60);
    const s = seconds % 60;
    return s > 0 ? `${m}m ${s}s` : `${m}m`;
  }
  const h = Math.floor(seconds / 3600);
  const m = Math.floor((seconds % 3600) / 60);
  return m > 0 ? `${h}h ${m}m` : `${h}h`;
}

function tryFormatJson(payload: string): string | null {
  try {
    return JSON.stringify(JSON.parse(payload), null, 2);
  } catch {
    return null;
  }
}

interface LogMessageItemProps {
  message: LogMessage;
  dateFormat: LogDateFormat;
  showSource: boolean;
  showQos: boolean;
  showRetained: boolean;
  nowMs: number;
}

const LogMessageItem = memo(function LogMessageItem({
  message: m,
  dateFormat,
  showSource,
  showQos,
  showRetained,
  nowMs,
}: LogMessageItemProps) {
  const [expanded, setExpanded] = useState(false);
  const [copiedPayload, setCopiedPayload] = useState(false);

  const timestampStr = useMemo(
    () => formatTimestamp(new Date(m.receivedAt), dateFormat),
    [m.receivedAt, dateFormat],
  );

  const props = m.properties;
  const hasProps = hasMessageProperties(props);
  const headerCount = props?.user_properties?.length ?? 0;
  const isJson = isJsonContentType(props?.content_type);

  const remainingTtl = useMemo(() => {
    if (props?.message_expiry === undefined) return null;
    const receivedMs = new Date(m.receivedAt).getTime();
    if (Number.isNaN(receivedMs)) return props.message_expiry;
    const expiresAt = receivedMs + props.message_expiry * 1000;
    return Math.ceil((expiresAt - nowMs) / 1000);
  }, [props?.message_expiry, m.receivedAt, nowMs]);

  const isExpired = remainingTtl !== null && remainingTtl <= 0;

  const formattedJson = useMemo(() => {
    if (!expanded) return null;
    if (
      !isJson &&
      !m.payload.trim().startsWith("{") &&
      !m.payload.trim().startsWith("[")
    ) {
      return null;
    }
    return tryFormatJson(m.payload);
  }, [expanded, isJson, m.payload]);

  const handleCopyJson = () => {
    const text = formattedJson ?? m.payload;
    navigator.clipboard?.writeText(text).then(() => {
      setCopiedPayload(true);
      setTimeout(() => setCopiedPayload(false), 1500);
    });
  };

  const rowOpacity = isExpired
    ? "opacity-40"
    : m.historical
      ? "opacity-50"
      : "";

  return (
    <div className={`leading-tight ${rowOpacity}`}>
      <span className="text-neutral-content/70">[{timestampStr}]</span>{" "}
      <span className="text-accent">{m.topic}</span>
      {showSource && m.sourcePanelId && (
        <Link
          to={`/dashboard?${m.sourceDashboardId ? `dashboard=${encodeURIComponent(m.sourceDashboardId)}&` : ""}panel=${encodeURIComponent(m.sourcePanelId)}`}
          className="badge badge-xs badge-info hover:badge-primary gap-0.5 ml-1 font-normal no-underline inline-flex items-center align-middle cursor-pointer max-w-[140px] truncate"
          title={`Sent by ${m.sourcePanelTitle || m.sourcePanelId}`}
          data-tip={`Panel: ${m.sourcePanelTitle || m.sourcePanelId}`}
        >
          <RiExternalLinkLine className="w-2.5 h-2.5 flex-shrink-0" />
          <span className="truncate">{m.sourcePanelTitle || "Panel"}</span>
        </Link>
      )}
      {showQos && m.qos !== undefined && (
        <span className="badge badge-xs badge-ghost ml-1">Q{m.qos}</span>
      )}
      {showRetained && m.retained && (
        <span className="badge badge-xs badge-warning ml-1">R</span>
      )}
      {props?.content_type && (
        <button
          type="button"
          onClick={() => setExpanded((e) => !e)}
          className={`badge badge-xs ml-1 cursor-pointer align-middle ${
            isJson ? "badge-accent badge-outline" : "badge-ghost"
          }`}
          title={`Content-Type: ${props.content_type}`}
        >
          {shortContentTypeLabel(props.content_type)}
        </button>
      )}
      {remainingTtl !== null && (
        <span
          className={`badge badge-xs ml-1 gap-0.5 align-middle ${
            isExpired ? "badge-ghost line-through" : "badge-ghost"
          }`}
          title={`Message Expiry Interval: ${props?.message_expiry}s`}
        >
          <MdAccessTime className="w-2.5 h-2.5" />
          {formatTtlSeconds(remainingTtl)}
        </span>
      )}
      {hasProps && (
        <button
          type="button"
          onClick={() => setExpanded((e) => !e)}
          className="badge badge-xs badge-info badge-outline hover:badge-info ml-1 gap-0.5 cursor-pointer align-middle"
          title="Inspect MQTT v5 properties & headers"
        >
          <span>{headerCount > 0 ? `${headerCount} hdr` : "v5"}</span>
          {expanded ? (
            <MdExpandLess className="w-3 h-3" />
          ) : (
            <MdExpandMore className="w-3 h-3" />
          )}
        </button>
      )}{" "}
      <span className={isJson ? "text-info/90" : ""}>{m.payload}</span>
      {expanded && props && (
        <div className="mt-1 mb-1.5 ml-3 p-2 rounded bg-base-300/15 border border-neutral-content/15 text-[11px] space-y-2">
          <div className="flex flex-wrap gap-x-4 gap-y-1">
            {props.content_type && (
              <div>
                <span className="text-neutral-content/50">Content-Type: </span>
                <span className="text-accent">{props.content_type}</span>
              </div>
            )}
            {props.payload_format !== undefined && (
              <div>
                <span className="text-neutral-content/50">Format: </span>
                <span>{props.payload_format === 1 ? "UTF-8" : "Binary"}</span>
              </div>
            )}
            {props.message_expiry !== undefined && (
              <div>
                <span className="text-neutral-content/50">Expiry: </span>
                <span>
                  {props.message_expiry}s
                  {remainingTtl !== null &&
                    ` (${remainingTtl > 0 ? `${formatTtlSeconds(remainingTtl)} left` : "expired"})`}
                </span>
              </div>
            )}
            {props.response_topic && (
              <div>
                <span className="text-neutral-content/50">
                  Response Topic:{" "}
                </span>
                <span className="text-accent">{props.response_topic}</span>
              </div>
            )}
            {props.correlation_data && (
              <div>
                <span className="text-neutral-content/50">Correlation: </span>
                <span>{props.correlation_data}</span>
              </div>
            )}
          </div>

          {props.user_properties && props.user_properties.length > 0 && (
            <div>
              <div className="text-[10px] uppercase tracking-wider text-neutral-content/50 mb-0.5">
                User Properties
              </div>
              <div className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-0.5 bg-neutral/40 rounded px-2 py-1">
                {props.user_properties.map((up, idx) => (
                  <div key={`${up.key}-${idx}`} className="contents">
                    <span className="text-info font-semibold">{up.key}</span>
                    <span className="text-neutral-content/90 break-all">
                      {up.value}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}

          {formattedJson && (
            <div>
              <div className="flex items-center justify-between mb-0.5">
                <span className="text-[10px] uppercase tracking-wider text-neutral-content/50">
                  Formatted JSON
                </span>
                <button
                  type="button"
                  onClick={handleCopyJson}
                  className="btn btn-ghost btn-xs btn-square h-5 w-5 min-h-0 text-neutral-content/70 hover:text-neutral-content"
                  title="Copy JSON"
                >
                  {copiedPayload ? (
                    <MdCheck className="w-3 h-3 text-success" />
                  ) : (
                    <MdContentCopy className="w-3 h-3" />
                  )}
                </button>
              </div>
              <pre className="bg-neutral/50 rounded p-2 overflow-x-auto text-[11px] leading-snug text-neutral-content/90">
                {formattedJson}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
});

interface LogPanelProps {
  panelId: string;
  brokerId: string;
  config: LogConfig;
}

export default function LogPanel({ panelId, brokerId, config }: LogPanelProps) {
  const [messages, setMessages] = useState<LogMessage[]>([]);
  const [paused, setPaused] = useState(false);
  const [nowMs, setNowMs] = useState(() => Date.now());
  const logContainerRef = useRef<HTMLDivElement>(null);
  const shouldAutoScrollRef = useRef(true);
  const maxMessages = config.maxMessages ?? 200;
  const dateFormat = config.dateFormat ?? "time";
  const showQos = config.showQos ?? false;
  const showRetained = config.showRetained ?? false;
  const showSource = config.showSource ?? true;
  const pausedRef = useRef(paused);

  const hasExpiringMessages = useMemo(
    () => messages.some((m) => m.properties?.message_expiry !== undefined),
    [messages],
  );

  useEffect(() => {
    if (!hasExpiringMessages) return;
    const id = setInterval(() => setNowMs(Date.now()), 1000);
    return () => clearInterval(id);
  }, [hasExpiringMessages]);

  useEffect(() => {
    pausedRef.current = paused;
  }, [paused]);

  useEffect(() => {
    // Clear buffer when switching topic/broker to avoid stale lines.
    shouldAutoScrollRef.current = true;
    const id = setTimeout(() => setMessages([]), 0);
    return () => clearTimeout(id);
  }, [brokerId, config.topics]);

  const { subscribe } = useWebSocket({
    onMessage: (data) => {
      if (pausedRef.current) return;
      try {
        const msg = JSON.parse(data) as {
          topic: string;
          payload: string;
          timestamp?: string;
          qos?: number;
          retained?: boolean;
          source_panel_id?: string;
          source_panel_title?: string;
          source_dashboard_id?: string;
          properties?: MessageProperties;
        };
        const entry: LogMessage = {
          receivedAt: normalizeTimestamp(msg.timestamp),
          topic: msg.topic,
          payload: msg.payload,
          qos: msg.qos,
          retained: msg.retained,
          sourcePanelId: msg.source_panel_id,
          sourcePanelTitle: msg.source_panel_title,
          sourceDashboardId: msg.source_dashboard_id,
          properties: msg.properties,
        };
        setMessages((prev) => {
          // Overlapping subscription filters (e.g. "foo/bar" and "foo/#") can
          // deliver the same physical message twice. Drop a live message when an
          // identical topic+payload arrived within a short window. Each backend
          // delivery is timestamped separately, so compare by window, not equality.
          const DEDUPE_WINDOW_MS = 75;
          const entryTime = new Date(entry.receivedAt).getTime();
          const isDuplicate = prev
            .slice(-10)
            .some(
              (m) =>
                !m.historical &&
                m.topic === entry.topic &&
                m.payload === entry.payload &&
                m.sourcePanelId === entry.sourcePanelId &&
                Math.abs(new Date(m.receivedAt).getTime() - entryTime) <=
                  DEDUPE_WINDOW_MS,
            );
          if (isDuplicate) return prev;
          const next = [...prev, entry];
          return next.length > maxMessages
            ? next.slice(next.length - maxMessages)
            : next;
        });
      } catch (error) {
        void error;
      }
    },
  });

  useEffect(() => {
    if (!brokerId || !config.topics) return;
    const topics = config.topics
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);
    if (topics.length === 0) return;

    let cancelled = false;
    Promise.all(
      topics.map((topic) =>
        api.getExplorerHistory(brokerId, topic).catch((error) => {
          void error;
          return [];
        }),
      ),
    ).then((results) => {
      if (cancelled) return;
      const hist: LogMessage[] = results
        .flat()
        .sort(
          (a, b) =>
            new Date(a.timestamp).getTime() - new Date(b.timestamp).getTime(),
        )
        .map((r) => ({
          receivedAt: normalizeTimestamp(r.timestamp),
          topic: r.topic,
          payload: r.payload,
          qos: r.qos,
          retained: r.retained,
          historical: true,
          sourcePanelId: r.source_panel_id,
          sourcePanelTitle: r.source_panel_title,
          sourceDashboardId: r.source_dashboard_id,
          properties: r.properties,
        }));
      // Merge history with already-received live messages to prevent flicker.
      setMessages((prev) => {
        const live = prev.filter((m) => !m.historical);
        const next = [...hist, ...live];
        return next.length > maxMessages
          ? next.slice(next.length - maxMessages)
          : next;
      });
    });
    return () => {
      cancelled = true;
    };
  }, [brokerId, config.topics, maxMessages]);

  useEffect(() => {
    if (!config.topics) return;
    const topicList = config.topics
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);
    subscribe({ panel_id: panelId, broker_id: brokerId, topics: topicList });
  }, [panelId, brokerId, config.topics, subscribe]);

  useLayoutEffect(() => {
    const el = logContainerRef.current;
    if (!el || paused || !shouldAutoScrollRef.current) return;
    el.scrollTop = el.scrollHeight;
  }, [messages, paused]);

  const handleLogScroll = () => {
    const el = logContainerRef.current;
    if (!el) return;
    const distanceToBottom = el.scrollHeight - el.scrollTop - el.clientHeight;
    shouldAutoScrollRef.current = distanceToBottom <= 24;
  };

  if (!config.topics?.trim()) {
    return (
      <div className="flex items-center justify-center h-full text-base-content/40 text-xs">
        No topic configured
      </div>
    );
  }

  return (
    <div className="flex flex-col h-full min-h-0 max-h-full overflow-hidden">
      <div className="flex gap-2 px-1 pb-1 shrink-0">
        <button className="btn btn-xs" onClick={() => setMessages([])}>
          Clear
        </button>
        <button
          className={`btn btn-xs ${paused ? "btn-warning" : ""}`}
          onClick={() => setPaused((p) => !p)}
        >
          {paused ? "Resume" : "Pause"}
        </button>
        <span className="text-xs text-base-content/50 ml-auto self-center">
          {messages.length} msgs
        </span>
      </div>
      <div
        ref={logContainerRef}
        onScroll={handleLogScroll}
        style={{ overflowAnchor: "none" }}
        className="flex-1 min-h-0 max-h-full overflow-y-auto bg-neutral text-neutral-content rounded font-mono text-xs p-2 space-y-0.5"
      >
        {messages.map((m, i) => (
          <LogMessageItem
            key={`${m.receivedAt}-${m.topic}-${i}`}
            message={m}
            dateFormat={dateFormat}
            showSource={showSource}
            showQos={showQos}
            showRetained={showRetained}
            nowMs={nowMs}
          />
        ))}
      </div>
    </div>
  );
}
