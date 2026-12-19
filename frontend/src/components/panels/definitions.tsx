import {
  MdAutoMode,
  MdBarChart,
  MdHorizontalRule,
  MdImage,
  MdInput,
  MdListAlt,
  MdNotes,
  MdSchedule,
  MdShowChart,
  MdSmartButton,
  MdSpeed,
  MdToggleOn,
  MdTune,
} from "react-icons/md";
import { api } from "../../api/client";
import BrokerStatsPanel, {
  type BrokerStatsConfig,
  BrokerStatsConfigModal,
} from "./BrokerStatsPanel";
import ButtonPanel, {
  type ButtonConfig,
  ButtonConfigModal,
} from "./ButtonPanel";
import CronPanel, { type CronConfig, CronConfigModal } from "./CronPanel";
import GaugePanel, { type GaugeConfig, GaugeConfigModal } from "./GaugePanel";
import GraphPanel, { type GraphConfig, GraphConfigModal } from "./GraphPanel";
import ImagePanel, { type ImageConfig, ImageConfigModal } from "./ImagePanel";
import InputPanel, { type InputConfig, InputConfigModal } from "./InputPanel";
import LogicPanel, { type LogicConfig, LogicConfigModal } from "./LogicPanel";
import LogPanel, { type LogConfig, LogConfigModal } from "./LogPanel";
import { mqttTopicMatches } from "./logicUtils";
import { describeTemplate, payloadIssue, VALUE_TOKEN } from "./payloadShape";
import SeparatorPanel, {
  type SeparatorConfig,
  SeparatorConfigModal,
} from "./SeparatorPanel";
import SliderPanel, {
  type SliderConfig,
  SliderConfigModal,
} from "./SliderPanel";
import { DEFAULT_MAX, DEFAULT_MIN } from "./sliderUtils";
import TextPanel, { type TextConfig, TextConfigModal } from "./TextPanel";
import TogglePanel, {
  type ToggleConfig,
  ToggleConfigModal,
} from "./TogglePanel";
import {
  DEFAULT_OFF_PAYLOAD,
  DEFAULT_ON_PAYLOAD,
  toggleWritePayloads,
} from "./toggleUtils";
import type { PanelDefinition, ValidationResult } from "./types";

/**
 * The command topic of a publishing panel: it has to exist, and it cannot carry
 * wildcards (they are legal on a state topic, which is only read).
 */
function commandTopicIssue(topic: string | undefined): string | null {
  const trimmed = (topic ?? "").trim();
  if (!trimmed) return "No topic configured";
  if (trimmed.includes("+") || trimmed.includes("#")) {
    return "Cannot publish to wildcard topics (+ or #)";
  }
  return null;
}

/** Both halves of "can this panel publish at all?", as one validation result. */
function publishIssueResult(
  topic: string | undefined,
  payload: string | null,
): ValidationResult | null {
  const topicProblem = commandTopicIssue(topic);
  if (topicProblem) {
    return {
      isValid: false,
      warning: topicProblem,
      errors: { topic: topicProblem },
    };
  }
  if (payload) {
    return { isValid: false, warning: payload, errors: { payload } };
  }
  return null;
}

export const gaugePanelDefinition: PanelDefinition<GaugeConfig> = {
  type: "gauge",
  label: "Gauge",
  category: "monitor",
  icon: MdSpeed,
  description: "Live value with range and thresholds",
  resolvePickedTopic: (_existing, picked) => picked,
  preview: (
    <div className="flex flex-col items-center justify-center h-full gap-1 p-2">
      <div className="relative flex items-center justify-center w-12 h-12">
        <svg
          viewBox="0 0 100 100"
          className="w-full h-full transform -rotate-90"
        >
          <circle
            cx="50"
            cy="50"
            r="40"
            fill="none"
            stroke="currentColor"
            strokeWidth="10"
            className="text-base-content/10"
          />
          <circle
            cx="50"
            cy="50"
            r="40"
            fill="none"
            stroke="currentColor"
            strokeWidth="10"
            strokeLinecap="round"
            strokeDasharray="251.327"
            strokeDashoffset="70"
            className="text-primary"
          />
        </svg>
        <span className="absolute text-[10px] font-bold font-mono text-base-content">
          24°C
        </span>
      </div>
      <span className="text-[10px] text-base-content/50 font-mono">
        sensor/temp
      </span>
    </div>
  ),
  Component: GaugePanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: GaugeConfigModal as any,
};

export const logPanelDefinition: PanelDefinition<LogConfig> = {
  type: "log",
  label: "Log",
  category: "monitor",
  icon: MdListAlt,
  description: "Streaming feed of incoming MQTT messages",
  preview: (
    <div className="flex flex-col h-full gap-1">
      <div className="flex gap-1 pb-1">
        <span className="btn btn-xs pointer-events-none">Clear</span>
        <span className="btn btn-xs pointer-events-none">Pause</span>
        <span className="text-xs text-base-content/50 ml-auto self-center">
          3 msgs
        </span>
      </div>
      <div className="flex-1 bg-neutral text-neutral-content rounded font-mono text-xs p-2 space-y-0.5">
        {[
          { topic: "sensor/temp", payload: "22.4" },
          { topic: "sensor/hum", payload: "61%" },
          { topic: "device/status", payload: "online" },
        ].map((m, i) => (
          <div key={i} className="leading-tight">
            <span className="text-neutral-content/70">[12:00:0{i}]</span>{" "}
            <span className="text-accent">{m.topic}</span>{" "}
            <span>{m.payload}</span>
          </div>
        ))}
      </div>
    </div>
  ),
  Component: LogPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: LogConfigModal as any,
};

export const graphPanelDefinition: PanelDefinition<GraphConfig> = {
  type: "graph",
  label: "Graph",
  category: "monitor",
  icon: MdShowChart,
  description: "Numeric payloads plotted over time",
  preview: (
    <div className="flex flex-col justify-center h-full gap-1 p-2">
      <svg viewBox="0 0 100 40" className="w-full">
        <path
          d="M0,34 L20,24 L40,28 L60,12 L80,18 L100,6 L100,40 L0,40 Z"
          className="text-primary"
          fill="currentColor"
          fillOpacity="0.15"
          stroke="none"
        />
        <polyline
          points="0,34 20,24 40,28 60,12 80,18 100,6"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          strokeLinecap="round"
          className="text-primary"
        />
      </svg>
      <span className="text-[10px] text-base-content/50 font-mono text-center">
        sensor/temp
      </span>
    </div>
  ),
  Component: GraphPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: GraphConfigModal as any,
};

export const brokerStatsPanelDefinition: PanelDefinition<BrokerStatsConfig> = {
  type: "stats",
  label: "Stats",
  category: "monitor",
  icon: MdBarChart,
  description: "Broker throughput and message rates",
  // This panel counts a broker, not a topic: with no filter it counts the lot.
  // Without saying so it falls to the generic "a panel needs a topic" rules,
  // which leave a blank-filter panel showing an empty state behind a warning
  // badge — for a config its own modal calls the default.
  isEmpty: () => null,
  validateConfig: (): ValidationResult => ({ isValid: true }),
  preview: (
    <div className="flex flex-col gap-2 h-full">
      <div className="grid grid-cols-2 gap-1">
        {[
          { label: "Msg/s", value: "4.2" },
          { label: "Total", value: "1.2k" },
          { label: "Topics", value: "8" },
          { label: "Data in", value: "3.1k" },
        ].map((s) => (
          <div key={s.label} className="bg-base-200 rounded p-1 text-center">
            <div className="text-xs text-base-content/50">{s.label}</div>
            <div className="text-sm font-bold">{s.value}</div>
          </div>
        ))}
      </div>
      <svg viewBox="0 0 100 30" className="w-full opacity-60">
        <polyline
          points="0,28 20,20 40,22 60,10 80,14 100,6"
          fill="none"
          stroke="currentColor"
          strokeWidth="2"
          className="text-primary"
        />
      </svg>
    </div>
  ),
  Component: BrokerStatsPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: BrokerStatsConfigModal as any,
};

export const buttonPanelDefinition: PanelDefinition<ButtonConfig> = {
  type: "button",
  label: "Button",
  category: "control",
  icon: MdSmartButton,
  description: "Publish a fixed payload on click",
  preview: (
    <div className="flex items-center justify-center h-full py-4">
      <button className="btn btn-primary btn-lg pointer-events-none">
        Click
      </button>
    </div>
  ),
  Component: ButtonPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: ButtonConfigModal as any,
};

export const inputPanelDefinition: PanelDefinition<InputConfig> = {
  type: "input",
  label: "Input",
  category: "control",
  icon: MdInput,
  description: "Type and publish a payload",
  isEmpty: (config) =>
    !config?.topic?.trim()
      ? {
          message: "No topic configured",
          actionLabel: "Set Topic",
        }
      : null,
  preview: (
    <div className="flex flex-col gap-2 p-1 h-full">
      <textarea
        className="textarea textarea-bordered font-mono flex-1 resize-none w-full text-xs pointer-events-none"
        placeholder="Enter payload…"
        readOnly
        value=""
      />
      <button className="btn btn-sm btn-primary pointer-events-none">
        Publish
      </button>
    </div>
  ),
  Component: InputPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: InputConfigModal as any,
};

export const cronPanelDefinition: PanelDefinition<CronConfig> = {
  type: "cron",
  label: "Cron",
  category: "control",
  icon: MdSchedule,
  description: "Publish on a cron schedule",
  isEmpty: (config) =>
    !config?.cron_expr?.trim()
      ? {
          message: "No schedule configured — open settings to set schedule",
          actionLabel: "Configure Schedule",
        }
      : null,
  onSaveConfig: async (panelId, config, brokerId) => {
    await api.post(`/api/cron/${panelId}`, {
      ...config,
      broker_id: brokerId,
    });
  },
  preview: (
    <div className="flex flex-col gap-3 p-1 h-full">
      <div className="flex items-center justify-between">
        <span className="text-xs font-mono bg-base-200 rounded px-2 py-1">
          every minute
        </span>
        <input
          type="checkbox"
          className="toggle toggle-primary toggle-sm pointer-events-none"
          readOnly
          checked
        />
      </div>
      <div className="flex flex-col items-center justify-center gap-1 flex-1">
        <div className="text-xs text-base-content/50">Next run in</div>
        <div className="text-xl font-bold font-mono">00:42</div>
        <progress
          className="progress progress-primary w-full"
          value={30}
          max="100"
        />
      </div>
    </div>
  ),
  Component: CronPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: CronConfigModal as any,
};

export const logicPanelDefinition: PanelDefinition<LogicConfig> = {
  type: "logic",
  label: "Logic",
  category: "control",
  icon: MdAutoMode,
  description: "Automate MQTT publishes based on incoming topic values",
  resolvePickedTopic: (_existing, picked) => picked,
  isEmpty: (config) =>
    !config?.source_topic?.trim() || !config?.target_topic?.trim()
      ? {
          message: "No rule configured — open settings to configure logic",
          actionLabel: "Configure Logic",
        }
      : null,
  validateConfig: (config): ValidationResult => {
    const source = (config?.source_topic ?? "").trim();
    if (!source) {
      return {
        isValid: false,
        warning: "Trigger topic is required",
        errors: { source_topic: "Trigger topic is required" },
      };
    }
    const target = (config?.target_topic ?? "").trim();
    if (!target) {
      return {
        isValid: false,
        warning: "Target topic is required",
        errors: { target_topic: "Target topic is required" },
      };
    }
    if (target.includes("+") || target.includes("#")) {
      return {
        isValid: false,
        warning: "Cannot publish to wildcard topics (+ or #)",
        errors: { target_topic: "Cannot publish to wildcard topics (+ or #)" },
      };
    }
    const targets = target.split(",").map((t) => t.trim());
    if (
      targets.some(
        (t) => mqttTopicMatches(source, t) || mqttTopicMatches(t, source),
      )
    ) {
      return {
        isValid: false,
        warning:
          "Target topic cannot match trigger topic (infinite loop prevention)",
        errors: { target_topic: "Target topic cannot match trigger topic" },
      };
    }
    return { isValid: true };
  },
  getHeaderMeta: (config) => {
    const source = config?.source_topic?.trim();
    const target = config?.target_topic?.trim();
    return {
      topicSummary:
        source && target
          ? `${source} → ${target}`
          : source || target || "not configured",
      payloadPreview: config?.payload,
    };
  },
  onSaveConfig: async (panelId, config, brokerId) => {
    await api.post(`/api/logic/${panelId}`, {
      ...config,
      broker_id: brokerId,
    });
  },
  preview: (
    <div className="flex flex-col gap-2 p-1.5 h-full text-xs justify-center">
      <div className="flex items-center justify-between">
        <span className="font-mono text-[10px] bg-base-200 px-1.5 py-0.5 rounded truncate max-w-[120px]">
          sensors/temp
        </span>
        <span className="badge badge-xs badge-success">enabled</span>
      </div>
      <div className="flex items-center gap-1 text-[11px] text-base-content/70">
        <span>IF value &gt; 30</span>
      </div>
      <div className="flex items-center gap-1 font-mono text-[10px] text-primary">
        <span>THEN "ON" → fan/set</span>
      </div>
    </div>
  ),
  Component: LogicPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: LogicConfigModal as any,
};

export const togglePanelDefinition: PanelDefinition<ToggleConfig> = {
  type: "toggle",
  label: "Toggle",
  category: "control",
  icon: MdToggleOn,
  description: "Switch a device on or off and reflect its state",
  resolvePickedTopic: (_existing, picked) => picked,
  isEmpty: (config) =>
    !config?.topic?.trim()
      ? {
          message: "No topic configured",
          actionLabel: "Set Topic",
        }
      : null,
  // The generic validator only inspects `topic`. Wildcards are illegal on the
  // command topic (it is published to) but fine on the state topic (read-only).
  validateConfig: (config): ValidationResult => {
    const topic = (config?.topic ?? "").trim();
    if (!topic) {
      return {
        isValid: false,
        warning: "No topic configured",
        errors: { topic: "Topic is required" },
      };
    }
    if (topic.includes("+") || topic.includes("#")) {
      return {
        isValid: false,
        warning: "Cannot publish to wildcard topics (+ or #)",
        errors: { topic: "Cannot publish to wildcard topics (+ or #)" },
      };
    }
    // The stored values as well as the bytes: a config seeded from a file can
    // hold an empty state inside a template, which renders as `{"v":}` — bytes
    // that are not empty and say nothing.
    const states = toggleWritePayloads(config ?? {});
    const on = config?.onPayload ?? DEFAULT_ON_PAYLOAD;
    const off = config?.offPayload ?? DEFAULT_OFF_PAYLOAD;
    if (!on.trim() || !off.trim() || !states.on.trim() || !states.off.trim()) {
      return {
        isValid: false,
        warning: "On and Off messages are required",
        errors: { payload: "On and Off messages are required" },
      };
    }
    if (states.on.trim() === states.off.trim()) {
      return {
        isValid: false,
        warning: "On and Off publish the same bytes",
        errors: { payload: "On and Off publish the same bytes" },
      };
    }
    // The same check the slider makes, and the same one the modal blocks Save
    // on: a message with no chip has nowhere to put either state, so the panel
    // falls back to publishing the bare values and the header must say so.
    const shape = payloadIssue({
      template: config?.payloadTemplate ?? VALUE_TOKEN,
    });
    if (shape) {
      return { isValid: false, warning: shape, errors: { payload: shape } };
    }
    return { isValid: true };
  },
  getHeaderMeta: (config) => {
    const topic = (config?.topic ?? "").trim();
    const stateTopic = config?.stateTopic?.trim();
    if (!topic) return { topicSummary: "not configured" };
    return {
      topicSummary: stateTopic ? `${topic} ⇄ ${stateTopic}` : topic,
      topicDetail: stateTopic
        ? `command → ${topic} · state ← ${stateTopic}`
        : `command and state → ${topic}`,
      payloadPreview: (() => {
        const states = toggleWritePayloads(config ?? {});
        return `${states.on.trim()} / ${states.off.trim()}`;
      })(),
    };
  },
  preview: (
    <div className="flex flex-col items-center justify-center h-full gap-2 p-2">
      <div className="relative rounded-full bg-success w-16 h-7">
        <span className="absolute inset-y-1 left-1 right-8 flex items-center justify-center text-[10px] font-bold tracking-wide text-success-content">
          ON
        </span>
        <span className="absolute top-1 right-1 w-5 h-5 rounded-full bg-base-100 shadow-md" />
      </div>
      <span className="text-[10px] text-base-content/50 font-mono">
        home/lamp/set
      </span>
    </div>
  ),
  Component: TogglePanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: ToggleConfigModal as any,
};

export const sliderPanelDefinition: PanelDefinition<SliderConfig> = {
  type: "slider",
  label: "Slider",
  category: "control",
  icon: MdTune,
  description: "Set a numeric value on a device and reflect its real position",
  resolvePickedTopic: (_existing, picked) => picked,
  isEmpty: (config) =>
    !config?.topic?.trim()
      ? {
          message: "No topic configured",
          actionLabel: "Set Topic",
        }
      : null,
  // Same split as the toggle: wildcards are illegal on the command topic (it is
  // published to) but fine on the state topic, which is only read.
  validateConfig: (config): ValidationResult => {
    const min = config?.min ?? DEFAULT_MIN;
    const max = config?.max ?? DEFAULT_MAX;
    const problem = publishIssueResult(
      config?.topic,
      payloadIssue({
        template: config?.payloadTemplate ?? VALUE_TOKEN,
      }) ??
        (config?.separateRead
          ? payloadIssue({
              template: config?.readTemplate ?? VALUE_TOKEN,
              mode: "read",
            })
          : null),
    );
    if (problem) return problem;
    if (!(max > min)) {
      return {
        isValid: false,
        warning: "High limit must be greater than Low limit",
        errors: { range: "High limit must be greater than Low limit" },
      };
    }
    return { isValid: true };
  },
  getHeaderMeta: (config) => {
    const topic = (config?.topic ?? "").trim();
    const stateTopic = config?.stateTopic?.trim();
    if (!topic) return { topicSummary: "not configured" };
    // The payload as the config modal shows it, so the two describe the panel
    // the same way. The range is already on the panel's own face.
    const sends = describeTemplate(config?.payloadTemplate ?? VALUE_TOKEN);
    const reads =
      config?.separateRead && config?.readTemplate
        ? describeTemplate(config.readTemplate)
        : null;
    return {
      topicSummary: stateTopic ? `${topic} ⇄ ${stateTopic}` : topic,
      topicDetail: stateTopic
        ? `command → ${topic} · value ← ${stateTopic}`
        : `command and value → ${topic}`,
      payloadPreview: reads ? `sends  ${sends}\nreads  ${reads}` : sends,
    };
  },
  preview: (
    <div className="flex flex-col items-center justify-center h-full gap-2 p-2">
      <span className="text-sm font-bold font-mono text-base-content">60%</span>
      <div className="relative w-20 h-1.5 rounded-full bg-base-content/15">
        <div className="absolute inset-y-0 left-0 w-3/5 rounded-full bg-primary" />
        <span className="absolute -top-1 left-3/5 -ml-2 w-4 h-4 rounded-full bg-primary shadow-md" />
      </div>
      <span className="text-[10px] text-base-content/50 font-mono">
        home/lamp/brightness
      </span>
    </div>
  ),
  Component: SliderPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: SliderConfigModal as any,
};

export const textPanelDefinition: PanelDefinition<TextConfig> = {
  type: "text",
  label: "Text",
  category: "visual",
  icon: MdNotes,
  isVisual: true,
  description: "Notes and headings in Markdown",
  isEmpty: (config) =>
    !config?.markdown?.trim()
      ? {
          message: "Empty text panel — open settings to add content",
          actionLabel: "Edit Text",
        }
      : null,
  preview: (
    <div className="flex flex-col gap-1 p-2 h-full justify-center">
      <div className="h-2 w-2/3 bg-base-content/30 rounded" />
      <div className="h-1.5 w-full bg-base-content/15 rounded" />
      <div className="h-1.5 w-5/6 bg-base-content/15 rounded" />
      <div className="h-1.5 w-3/4 bg-base-content/15 rounded" />
    </div>
  ),
  Component: TextPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: TextConfigModal as any,
};

export const separatorPanelDefinition: PanelDefinition<SeparatorConfig> = {
  type: "separator",
  label: "Separator",
  category: "visual",
  icon: MdHorizontalRule,
  isVisual: true,
  description: "Break the grid into groups",
  getMinMaxConstraints: (config) => {
    const orient = config?.orientation ?? "horizontal";
    if (orient === "horizontal") {
      return { minW: 1, minH: 1, maxH: 1 };
    }
    return { minW: 1, minH: 1, maxW: 1 };
  },
  // Orientation moves the bar to the other axis. The span it had on the axis it
  // just left says nothing about the one it lands on, so it collapses to the
  // smallest legal size and the user drags it to the length they want.
  adjustSizeForConfig: (config, { w, h }) => {
    const orient = config?.orientation ?? "horizontal";
    const fits = orient === "horizontal" ? h <= 1 : w <= 1;
    return fits ? null : { w: 1, h: 1 };
  },
  preview: (
    <div className="flex items-center justify-center h-full px-2">
      <div className="w-full h-0.5 bg-base-content/40 rounded-full" />
    </div>
  ),
  Component: SeparatorPanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: SeparatorConfigModal as any,
};

export const imagePanelDefinition: PanelDefinition<ImageConfig> = {
  type: "image",
  label: "Image",
  category: "visual",
  icon: MdImage,
  isVisual: true,
  description: "Static picture or logo",
  isEmpty: (config) =>
    !config?.src?.trim()
      ? {
          message: "No image — open settings to choose one",
          actionLabel: "Choose Image",
        }
      : null,
  preview: (
    <div className="flex items-center justify-center h-full p-2">
      <div className="flex items-center justify-center w-full h-full bg-base-200 rounded">
        <MdImage className="text-3xl text-base-content/30" />
      </div>
    </div>
  ),
  Component: ImagePanel,
  // biome-ignore lint/suspicious/noExplicitAny: panel definitions use heterogeneous config shapes
  ConfigModal: ImageConfigModal as any,
};
