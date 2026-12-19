import { useEffect, useRef, useState } from "react";
import { MdBarChart } from "react-icons/md";
import { api } from "../../api/client";
import type { BrokerStatus } from "../../hooks/useBrokers";
import { useWebSocket } from "../../hooks/useWebSocket";
import {
  BrokerTopicCard,
  brokerPresence,
  brokerRules,
  ConfigCard,
  ConfigGroup,
  defaultBrokerId,
  PanelConfigModal,
  SwitchRow,
  useConfigValidation,
} from "./config";

type TimeRange = 60 | 300 | 900 | 3600;

const RANGE_LABELS: Record<TimeRange, string> = {
  60: "60 s",
  300: "5 min",
  900: "15 min",
  3600: "1 hr",
};

const RANGE_OPTIONS: { value: TimeRange; pill: string }[] = [
  { value: 60, pill: "1m" },
  { value: 300, pill: "5m" },
  { value: 900, pill: "15m" },
  { value: 3600, pill: "1h" },
];

// How often to re-fetch the history-backed series, scaled to the range so the
// view stays live without hammering the backend on wide windows.
const REFRESH_MS: Record<TimeRange, number> = {
  60: 5000,
  300: 10000,
  900: 30000,
  3600: 60000,
};

export interface BrokerStatsConfig {
  topic?: string;
  defaultRange?: TimeRange;
  showStatTiles?: boolean;
  showChart?: boolean;
  showTopicBreakdown?: boolean;
}

interface ModalProps {
  config: BrokerStatsConfig;
  brokerId: string;
  brokerStatuses: BrokerStatus[];
  onSave: (cfg: BrokerStatsConfig, brokerId: string) => void;
  onClose: () => void;
  onPickTopic?: (data: {
    currentTopic: string;
    selectedBrokerId: string;
    draftConfig?: BrokerStatsConfig;
  }) => void;
  initialTopic?: string;
  initialBrokerId?: string;
}

export function BrokerStatsConfigModal({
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
  const [topic, setTopic] = useState(initialTopic ?? config.topic ?? "");
  const [defaultRange, setDefaultRange] = useState<TimeRange>(
    config.defaultRange ?? 60,
  );
  const [selectedBrokerId, setSelectedBrokerId] = useState(
    initialBrokerId || brokerId || fallbackBroker,
  );
  const [showStatTiles, setShowStatTiles] = useState(
    config.showStatTiles !== false,
  );
  const [showChart, setShowChart] = useState(config.showChart !== false);
  const [showTopicBreakdown, setShowTopicBreakdown] = useState(
    config.showTopicBreakdown !== false,
  );

  // An empty filter is the honest default here — it means "everything this
  // broker carries" — so the topic is never a reason Save is off.
  const { blockerReason } = useConfigValidation(
    brokerRules(brokerStatuses.length),
  );

  return (
    <PanelConfigModal
      icon={MdBarChart}
      title="Stats Configuration"
      brokerStatus={brokerPresence(brokerStatuses, selectedBrokerId)}
      blockerReason={blockerReason}
      onCancel={onClose}
      onSave={() =>
        onSave(
          {
            topic: topic.trim(),
            defaultRange,
            showStatTiles,
            showChart,
            showTopicBreakdown,
          },
          selectedBrokerId || fallbackBroker,
        )
      }
    >
      <ConfigGroup heading="Read">
        <BrokerTopicCard
          brokers={brokerStatuses}
          brokerId={selectedBrokerId}
          onBrokerChange={setSelectedBrokerId}
          topic={topic}
          onTopicChange={setTopic}
          topicPlaceholder="# (everything)"
          help="Wildcards supported. Leave blank for all topics."
          onExplore={
            onPickTopic
              ? () =>
                  onPickTopic({
                    currentTopic: "",
                    selectedBrokerId,
                    draftConfig: { topic, defaultRange },
                  })
              : undefined
          }
        />
      </ConfigGroup>

      <ConfigGroup heading="Appearance">
        <ConfigCard title="Default Time Range">
          <select
            className="select select-bordered w-full min-w-0 h-8 min-h-8 text-xs"
            aria-label="Default time range"
            value={defaultRange}
            onChange={(e) =>
              setDefaultRange(Number(e.target.value) as TimeRange)
            }
          >
            <option value={60}>1 minute</option>
            <option value={300}>5 minutes</option>
            <option value={900}>15 minutes</option>
            <option value={3600}>1 hour</option>
          </select>
        </ConfigCard>

        <ConfigCard title="Visible sections">
          <SwitchRow
            name="Stat tiles"
            note="Key metrics summary"
            on={showStatTiles}
            onToggle={setShowStatTiles}
          />
          <SwitchRow
            name="Chart"
            note="Throughput graph"
            on={showChart}
            onToggle={setShowChart}
          />
          <SwitchRow
            name="Topic breakdown"
            note="Top active topics"
            on={showTopicBreakdown}
            onToggle={setShowTopicBreakdown}
          />
        </ConfigCard>
      </ConfigGroup>
    </PanelConfigModal>
  );
}

interface ActivityTopic {
  topic: string;
  count: number;
  lastSeenMs: number;
}

interface ActivityData {
  bucketSeconds: number;
  counts: number[]; // dense, oldest -> newest, length = buckets
  total: number;
  totalBytes: number;
  topics: ActivityTopic[];
}

interface LiveRate {
  rate: number; // msgs/sec over the last second
  delta: number; // change vs the previous second
  liveTime: string;
  nowMs: number;
}

interface BrokerStatsPanelProps {
  panelId: string;
  brokerId: string;
  config: BrokerStatsConfig;
}

// Parse a SQLite UTC timestamp ("YYYY-MM-DD HH:MM:SS") into epoch ms.
function parseTs(value: string): number {
  if (!value) return 0;
  const iso = /[zZ]|[+-]\d\d:?\d\d$/.test(value)
    ? value
    : value.replace(" ", "T") + "Z";
  const ms = new Date(iso).getTime();
  return Number.isNaN(ms) ? 0 : ms;
}

function formatAge(lastSeen: number, now: number): string {
  if (lastSeen === 0) return "—";
  const age = Math.max(0, Math.floor((now - lastSeen) / 1000));
  if (age < 3) return "now";
  if (age < 60) return `${age}s`;
  return `${Math.floor(age / 60)}m`;
}

function secAgoLabel(n: number): string {
  if (n <= 0) return "now";
  if (n < 60) return `-${n}s`;
  return `-${Math.round(n / 60)}m`;
}

export default function BrokerStatsPanel({
  panelId,
  brokerId,
  config,
}: BrokerStatsPanelProps) {
  // Blank means "everything this broker carries" — what the config modal
  // offers, what its placeholder shows, and why the topic is never a reason
  // Save is off. The panel has to honour that rather than sit on an empty
  // state the modal never warned about.
  const topicFilter = (config.topic ?? "").trim() || "#";
  const showStatTiles = config.showStatTiles !== false;
  const showChart = config.showChart !== false;
  const showTopicBreakdown = config.showTopicBreakdown !== false;
  // The pills change the window live, so it is state — but the panel is never
  // remounted when its config is saved, and reading the setting only at mount
  // left a freshly saved window invisible until a reload. Tracking the saved
  // value alongside it means a save resets the view, while a pill the user
  // pressed still wins until the setting itself changes again.
  const savedRange = config.defaultRange ?? 60;
  const [seenSavedRange, setSeenSavedRange] = useState<TimeRange>(savedRange);
  const [currentRange, setCurrentRange] = useState<TimeRange>(savedRange);
  if (seenSavedRange !== savedRange) {
    setSeenSavedRange(savedRange);
    setCurrentRange(savedRange);
  }
  const [activity, setActivity] = useState<ActivityData | null>(null);
  const [liveRate, setLiveRate] = useState<LiveRate>(() => ({
    rate: 0,
    delta: 0,
    liveTime: "—",
    nowMs: Date.now(),
  }));

  const canvasRef = useRef<HTMLCanvasElement>(null);
  // Live overlay accumulators — mutated only in callbacks, never read in render.
  const liveCounterRef = useRef(0); // resets every second (drives Msg/sec tile)
  const lastRateRef = useRef(0); // previous second's rate (for the delta)
  const hoverBucketRef = useRef<number | null>(null);

  // History-backed series: fetch on change, then refresh on an interval.
  useEffect(() => {
    if (!brokerId || !topicFilter) return;
    let cancelled = false;
    const load = () => {
      api
        .getActivity(brokerId, topicFilter, currentRange)
        .then((data) => {
          if (cancelled) return;
          setActivity({
            bucketSeconds: data.bucket_seconds,
            counts: data.buckets.map((b) => b.count),
            total: data.total,
            totalBytes: data.total_bytes,
            topics: data.topics.map((t) => ({
              topic: t.topic,
              count: t.count,
              lastSeenMs: parseTs(t.last_seen),
            })),
          });
        })
        .catch(() => {});
    };
    load();
    const id = setInterval(load, REFRESH_MS[currentRange]);
    return () => {
      cancelled = true;
      clearInterval(id);
    };
  }, [brokerId, topicFilter, currentRange]);

  const { subscribe } = useWebSocket({
    onMessage: () => {
      // The hub only delivers messages matching this panel's subscription.
      liveCounterRef.current += 1;
    },
  });

  useEffect(() => {
    if (!brokerId || !topicFilter) return;
    const topicList = topicFilter
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);
    if (topicList.length === 0) return;
    subscribe({
      panel_id: panelId,
      broker_id: brokerId,
      topics: topicList,
    });
  }, [panelId, brokerId, topicFilter, subscribe]);

  // Per-second tick: publish the live Msg/sec rate and a clock for ages.
  useEffect(() => {
    const id = setInterval(() => {
      const rate = liveCounterRef.current;
      liveCounterRef.current = 0;
      const delta = rate - lastRateRef.current;
      lastRateRef.current = rate;
      setLiveRate({
        rate,
        delta,
        liveTime: new Date().toLocaleTimeString("en-GB", {
          hour: "2-digit",
          minute: "2-digit",
          second: "2-digit",
        }),
        nowMs: Date.now(),
      });
    }, 1000);
    return () => clearInterval(id);
  }, []);

  // Chart drawing kept in a ref so resize and data effects share one closure.
  const drawRef = useRef<() => void>(() => {});
  useEffect(() => {
    drawRef.current = () => {
      const canvas = canvasRef.current;
      if (!canvas) return;
      const ctx = canvas.getContext("2d");
      if (!ctx) return;
      const r = canvas.getBoundingClientRect();
      if (r.width === 0) return;
      const dpr = window.devicePixelRatio || 1;
      canvas.width = r.width * dpr;
      canvas.height = r.height * dpr;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);

      const W = r.width;
      const H = r.height;
      ctx.clearRect(0, 0, W, H);

      const bucketSeconds = activity?.bucketSeconds ?? 1;
      const data = activity
        ? activity.counts.map((c) => c / bucketSeconds)
        : [];
      // Pin the last (incomplete) bucket to the live 1s rate so the right edge
      // stays smooth — avoids the spike/dip cycle caused by delta accumulation.
      if (data.length > 0) {
        data[data.length - 1] = liveRate.rate;
      }
      if (data.length === 0) return;

      const maxV = Math.max(...data, 0.5);
      // Hide axes when the canvas is too short to render them without clipping.
      const showXAxis = H >= 36;
      const showYAxis = W >= 60;
      const pad = {
        t: 8,
        b: showXAxis ? 18 : 4,
        l: showYAxis ? 28 : 4,
        r: 6,
      };
      const iW = W - pad.l - pad.r;
      const iH = H - pad.t - pad.b;
      if (iH <= 0) return;
      const denom = data.length > 1 ? data.length - 1 : 1;
      const xOf = (i: number) => pad.l + (i / denom) * iW;
      const yOf = (v: number) => pad.t + iH - (v / (maxV * 1.15)) * iH;

      // Resolve theme tokens from computed style for full navbar theme reactivity
      const cs = getComputedStyle(canvas);
      const primaryColor =
        cs.getPropertyValue("--color-primary").trim() || "#3b82f6";
      const base300Color =
        cs.getPropertyValue("--color-base-300").trim() ||
        "rgba(128, 128, 128, 0.2)";
      const baseContentColor =
        cs.getPropertyValue("--color-base-content").trim() || "#6b7280";
      const base100Color =
        cs.getPropertyValue("--color-base-100").trim() || "#1f2937";

      // Gridlines + y labels
      [0.25, 0.5, 0.75, 1].forEach((f) => {
        const y = pad.t + iH - f * iH;
        ctx.beginPath();
        ctx.strokeStyle = base300Color;
        ctx.lineWidth = 1;
        ctx.setLineDash([3, 5]);
        ctx.moveTo(pad.l, y);
        ctx.lineTo(W - pad.r, y);
        ctx.stroke();
        ctx.setLineDash([]);
        if (showYAxis) {
          ctx.fillStyle = `color-mix(in srgb, ${baseContentColor} 65%, transparent)`;
          ctx.font = "8px monospace";
          ctx.textAlign = "right";
          ctx.fillText((maxV * 1.15 * f).toFixed(1), pad.l - 4, y + 3);
        }
      });

      // X-axis labels — count scaled to available width so labels never overlap.
      if (showXAxis) {
        ctx.fillStyle = `color-mix(in srgb, ${baseContentColor} 65%, transparent)`;
        ctx.font = "8px monospace";
        ctx.textAlign = "center";
        const ticks = Math.min(
          Math.max(2, Math.floor(iW / 30)),
          6,
          data.length,
        );
        for (let i = 0; i < ticks; i++) {
          const idx =
            ticks > 1 ? Math.round((i * (data.length - 1)) / (ticks - 1)) : 0;
          const secAgo = (data.length - 1 - idx) * bucketSeconds;
          ctx.fillText(secAgoLabel(secAgo), xOf(idx), H - 3);
        }
      }

      // Area gradient
      const grad = ctx.createLinearGradient(0, pad.t, 0, pad.t + iH);
      grad.addColorStop(
        0,
        `color-mix(in srgb, ${primaryColor} 30%, transparent)`,
      );
      grad.addColorStop(
        0.7,
        `color-mix(in srgb, ${primaryColor} 6%, transparent)`,
      );
      grad.addColorStop(
        1,
        `color-mix(in srgb, ${primaryColor} 1%, transparent)`,
      );
      ctx.beginPath();
      data.forEach((v, i) => {
        if (i === 0) {
          ctx.moveTo(xOf(i), yOf(v));
        } else {
          ctx.lineTo(xOf(i), yOf(v));
        }
      });
      ctx.lineTo(xOf(data.length - 1), pad.t + iH);
      ctx.lineTo(xOf(0), pad.t + iH);
      ctx.closePath();
      ctx.fillStyle = grad;
      ctx.fill();

      // Line
      ctx.beginPath();
      data.forEach((v, i) => {
        if (i === 0) {
          ctx.moveTo(xOf(i), yOf(v));
        } else {
          ctx.lineTo(xOf(i), yOf(v));
        }
      });
      ctx.strokeStyle = primaryColor;
      ctx.lineWidth = 1.8;
      ctx.lineJoin = "round";
      ctx.stroke();

      // Live cursor dot
      const ex = xOf(data.length - 1);
      const ey = yOf(data[data.length - 1]);
      ctx.beginPath();
      ctx.arc(ex, ey, 5, 0, Math.PI * 2);
      ctx.fillStyle = `color-mix(in srgb, ${primaryColor} 22%, transparent)`;
      ctx.fill();
      ctx.beginPath();
      ctx.arc(ex, ey, 2.5, 0, Math.PI * 2);
      ctx.fillStyle = primaryColor;
      ctx.fill();

      // Hover crosshair + tooltip
      const hi = hoverBucketRef.current;
      if (hi !== null && hi >= 0 && hi < data.length) {
        const hx = xOf(hi);
        const hy = yOf(data[hi]);

        // Vertical rule
        ctx.beginPath();
        ctx.strokeStyle = `color-mix(in srgb, ${baseContentColor} 25%, transparent)`;
        ctx.lineWidth = 1;
        ctx.setLineDash([3, 4]);
        ctx.moveTo(hx, pad.t);
        ctx.lineTo(hx, pad.t + iH);
        ctx.stroke();
        ctx.setLineDash([]);

        // Dot on the line
        ctx.beginPath();
        ctx.arc(hx, hy, 3.5, 0, Math.PI * 2);
        ctx.fillStyle = base100Color;
        ctx.fill();
        ctx.beginPath();
        ctx.arc(hx, hy, 2, 0, Math.PI * 2);
        ctx.fillStyle = primaryColor;
        ctx.fill();

        // Tooltip
        const secAgo = (data.length - 1 - hi) * bucketSeconds;
        const label = `${data[hi].toFixed(2)}/s  ${secAgoLabel(secAgo)}`;
        ctx.font = "bold 9px monospace";
        const tw = ctx.measureText(label).width;
        const boxW = tw + 10;
        const boxH = 16;
        const tipX = Math.min(hx + 8, W - pad.r - boxW);
        const tipY = Math.max(hy - boxH - 4, pad.t);
        ctx.fillStyle = `color-mix(in srgb, ${base100Color} 90%, ${baseContentColor})`;
        ctx.beginPath();
        ctx.roundRect(tipX, tipY, boxW, boxH, 3);
        ctx.fill();
        ctx.fillStyle = baseContentColor;
        ctx.textAlign = "left";
        ctx.fillText(label, tipX + 5, tipY + boxH - 4);
      }
    };
  });

  // Redraw when the data or the live tick changes.
  useEffect(() => {
    drawRef.current();
  }, [activity, liveRate, currentRange]);

  const panelRootRef = useRef<HTMLDivElement>(null);

  // Redraw whenever the panel itself resizes (covers both window resize and panel drag).
  useEffect(() => {
    const el = panelRootRef.current;
    if (!el || typeof ResizeObserver === "undefined") return;
    const observer = new ResizeObserver(() => drawRef.current());
    observer.observe(el);
    return () => observer.disconnect();
  }, []);

  // Redraw when theme attribute changes on documentElement
  useEffect(() => {
    if (typeof MutationObserver === "undefined") return;
    const observer = new MutationObserver((mutations) => {
      for (const m of mutations) {
        if (
          m.type === "attributes" &&
          (m.attributeName === "data-theme" || m.attributeName === "class")
        ) {
          drawRef.current();
          break;
        }
      }
    });
    observer.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ["data-theme", "class"],
    });
    return () => observer.disconnect();
  }, []);

  const { rate, delta, liveTime, nowMs } = liveRate;
  const total = activity?.total ?? 0;
  const totalKb = (activity?.totalBytes ?? 0) / 1024;
  const topics = activity?.topics ?? [];
  const maxCount = Math.max(1, ...topics.map((t) => t.count));

  return (
    <div
      ref={panelRootRef}
      className="flex flex-col h-full text-xs overflow-hidden"
    >
      {/* Time range bar */}
      <div className="flex items-center gap-1 px-1 pb-1.5 border-b border-base-300 overflow-hidden shrink-0">
        {RANGE_OPTIONS.map((opt) => (
          <button
            key={opt.value}
            className={`btn btn-xs btn-ghost rounded-full px-2.5 ${
              currentRange === opt.value
                ? "bg-primary/20 text-primary"
                : "text-base-content/50"
            }`}
            onClick={() => setCurrentRange(opt.value)}
          >
            {opt.pill}
          </button>
        ))}
        <div className="ml-auto flex items-center gap-1.5 text-[10px] text-base-content/50 tabular-nums">
          <span className="w-1.5 h-1.5 rounded-full bg-success animate-pulse" />
          {liveTime}
        </div>
      </div>

      {/* Stat tiles */}
      {showStatTiles && (
        <div className="grid grid-cols-4 border-b border-base-300 shrink-0">
          <div className="px-2 py-2 border-r border-base-300">
            <div className="text-[10px] uppercase tracking-wide text-base-content/45">
              Msg / sec
            </div>
            <div className="text-xl font-semibold tabular-nums leading-none mt-1">
              {rate.toFixed(1)}
              <span className="text-xs font-normal text-base-content/50">
                /s
              </span>
            </div>
            <div
              className={`text-[11px] tabular-nums mt-1 min-h-3.5 ${
                Math.abs(delta) < 0.05
                  ? "text-base-content/50"
                  : delta > 0
                    ? "text-success"
                    : "text-error"
              }`}
            >
              {Math.abs(delta) < 0.05
                ? "—"
                : delta > 0
                  ? `▲ ${delta.toFixed(1)}/s`
                  : `▼ ${Math.abs(delta).toFixed(1)}/s`}
            </div>
          </div>
          <div className="px-2 py-2 border-r border-base-300">
            <div className="text-[10px] uppercase tracking-wide text-base-content/45">
              Total msgs
            </div>
            <div className="text-xl font-semibold tabular-nums leading-none mt-1">
              {total.toLocaleString()}
            </div>
            <div className="text-[11px] tabular-nums mt-1 min-h-3.5 text-base-content/50">
              in {RANGE_LABELS[currentRange]}
            </div>
          </div>
          <div className="px-2 py-2 border-r border-base-300">
            <div className="text-[10px] uppercase tracking-wide text-base-content/45">
              Active topics
            </div>
            <div className="text-xl font-semibold tabular-nums leading-none mt-1">
              {topics.length}
            </div>
            <div className="min-h-3.5 mt-1">&nbsp;</div>
          </div>
          <div className="px-2 py-2">
            <div className="text-[10px] uppercase tracking-wide text-base-content/45">
              Data in
            </div>
            <div className="text-xl font-semibold tabular-nums leading-none mt-1">
              {totalKb.toFixed(1)}
              <span className="text-xs font-normal text-base-content/50">
                {" "}
                kb
              </span>
            </div>
            <div className="min-h-3.5 mt-1">&nbsp;</div>
          </div>
        </div>
      )}

      {/* Chart */}
      {showChart && (
        <div className="px-2 py-2 border-b border-base-300 flex-1 flex flex-col">
          <div className="text-[10px] uppercase tracking-wide text-base-content/45 mb-2 shrink-0">
            Message rate — last {RANGE_LABELS[currentRange]}
          </div>
          {/* Wrapper owns the flex height; canvas is absolute so its width/height
              attributes never affect flex layout and don't trigger relayout loops. */}
          <div
            className={`relative flex-1 ${!showTopicBreakdown ? "min-h-22" : "min-h-12"}`}
          >
            <canvas
              ref={canvasRef}
              className="absolute inset-0 w-full h-full"
              onMouseMove={(e) => {
                const canvas = canvasRef.current;
                if (!canvas || !activity) return;
                const rect = canvas.getBoundingClientRect();
                const x = e.clientX - rect.left;
                const n = activity.counts.length;
                const iW = rect.width - 28 - 6;
                const idx = Math.round(((x - 28) / iW) * (n - 1));
                hoverBucketRef.current = Math.max(0, Math.min(n - 1, idx));
                drawRef.current();
              }}
              onMouseLeave={() => {
                hoverBucketRef.current = null;
                drawRef.current();
              }}
            />
          </div>
        </div>
      )}

      {/* Topic breakdown */}
      {showTopicBreakdown && (
        <>
          <div className="flex items-center px-2 py-1.5 border-b border-base-300 shrink-0">
            <div className="flex-1 text-[10px] uppercase tracking-wide text-base-content/45">
              Topic breakdown
            </div>
            <div className="w-12 text-right text-[10px] uppercase text-base-content/45">
              rate
            </div>
            <div className="w-20" />
            <div className="w-12 text-right text-[10px] uppercase text-base-content/45">
              msgs
            </div>
            <div className="w-12 text-right text-[10px] uppercase text-base-content/45">
              last
            </div>
          </div>
          <div
            className={`min-h-0 overflow-y-auto ${showChart ? "max-h-1/3" : "flex-1"}`}
          >
            {topics.length === 0 ? (
              <div className="px-2 py-4 text-center text-base-content/40">
                No messages in this range
              </div>
            ) : (
              topics.map((t) => (
                <div
                  key={t.topic}
                  className="flex items-center gap-2 px-2 py-1.5 border-b border-base-200 hover:bg-base-content/5"
                >
                  <div className="flex-1 min-w-0 font-mono text-accent truncate">
                    {t.topic}
                  </div>
                  <div className="w-10 text-right text-base-content/50 tabular-nums">
                    {(t.count / currentRange).toFixed(1)}/s
                  </div>
                  <div className="w-20 h-0.75 rounded-full bg-base-300 overflow-hidden shrink-0">
                    <div
                      className="h-full rounded-full bg-primary transition-[width] duration-500"
                      style={{ width: `${(t.count / maxCount) * 100}%` }}
                    />
                  </div>
                  <div className="w-12 text-right text-base-content/70 tabular-nums">
                    {t.count.toLocaleString()}
                  </div>
                  <div className="w-12 text-right text-base-content/40">
                    {formatAge(t.lastSeenMs, nowMs)}
                  </div>
                </div>
              ))
            )}
          </div>
        </>
      )}
    </div>
  );
}
