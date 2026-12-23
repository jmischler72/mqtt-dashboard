import { useMemo, useState } from "react";
import {
  MdAccessTime,
  MdAdd,
  MdExpandLess,
  MdExpandMore,
} from "react-icons/md";
import {
  RiCloseLine as CloseIcon,
  RiErrorWarningLine as WarningIcon,
} from "react-icons/ri";
import type { MessageProperties, UserProperty } from "../../api/client";
import { PublishOptionsCard } from "../panels/config";
import InputPanel from "../panels/InputPanel";

/**
 * Once someone has read why a wildcard topic cannot be published to, they know
 * it for every wildcard topic — so the dismissal is remembered across sessions
 * and topics rather than reappearing on each new `+`/`#` selection.
 */
const WILDCARD_NOTICE_KEY = "mqtt_wildcard_publish_notice_dismissed";

const CONTENT_TYPE_PRESETS = [
  { value: "", label: "None" },
  { value: "application/json", label: "application/json" },
  { value: "text/plain", label: "text/plain" },
  { value: "application/octet-stream", label: "application/octet-stream" },
];

interface Props {
  brokerId: string;
  selectedTopic: string;
  brokerVersion?: string;
}

export default function ExplorerPublishPanel({
  brokerId,
  selectedTopic,
  brokerVersion,
}: Props) {
  const [qos, setQos] = useState(0);
  const [retain, setRetain] = useState(false);
  const [showV5Props, setShowV5Props] = useState(false);
  const [contentType, setContentType] = useState("");
  const [payloadFormat, setPayloadFormat] = useState<"" | "0" | "1">("");
  const [messageExpiry, setMessageExpiry] = useState("");
  const [userProps, setUserProps] = useState<UserProperty[]>([]);
  const [noticeDismissed, setNoticeDismissed] = useState(
    () => localStorage.getItem(WILDCARD_NOTICE_KEY) === "true",
  );

  const isWildcard = selectedTopic.includes("+") || selectedTopic.includes("#");
  const isV311 = brokerVersion === "3.1.1";

  const properties = useMemo<MessageProperties | undefined>(() => {
    const out: MessageProperties = {};
    const trimmedCT = contentType.trim();
    if (trimmedCT) {
      out.content_type = trimmedCT;
    }
    if (payloadFormat === "0" || payloadFormat === "1") {
      out.payload_format = Number(payloadFormat);
    }
    const parsedExpiry = Number.parseInt(messageExpiry, 10);
    if (
      messageExpiry.trim() !== "" &&
      Number.isFinite(parsedExpiry) &&
      parsedExpiry >= 0
    ) {
      out.message_expiry = parsedExpiry;
    }
    const validHeaders = userProps.filter((up) => up.key.trim() !== "");
    if (validHeaders.length > 0) {
      out.user_properties = validHeaders.map((up) => ({
        key: up.key.trim(),
        value: up.value,
      }));
    }
    return Object.keys(out).length > 0 ? out : undefined;
  }, [contentType, payloadFormat, messageExpiry, userProps]);

  const activePropCount = useMemo(() => {
    if (!properties) return 0;
    let count = 0;
    if (properties.content_type) count++;
    if (properties.payload_format !== undefined) count++;
    if (properties.message_expiry !== undefined) count++;
    if (properties.user_properties) count += properties.user_properties.length;
    return count;
  }, [properties]);

  const dismissNotice = () => {
    localStorage.setItem(WILDCARD_NOTICE_KEY, "true");
    setNoticeDismissed(true);
  };

  if (isWildcard) {
    if (noticeDismissed) return null;
    return (
      <div className="w-full flex items-center justify-between gap-3 px-3 py-1.5 rounded-lg bg-warning/10 border border-warning/25 text-xs">
        <div className="flex items-center gap-2 min-w-0">
          <WarningIcon className="text-sm text-warning shrink-0" />
          <span className="text-base-content/80 text-xs">
            Wildcards (
            <code className="font-mono font-semibold text-warning">+</code> /{" "}
            <code className="font-mono font-semibold text-warning">#</code>)
            cannot be published to.
          </span>
        </div>
        <button
          type="button"
          className="btn btn-xs btn-ghost btn-square text-base-content/50 hover:text-base-content shrink-0"
          title="Dismiss warning"
          onClick={dismissNotice}
        >
          <CloseIcon className="text-sm" />
        </button>
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-2">
      <InputPanel
        brokerId={brokerId}
        config={{ qos, retain }}
        overrideTopic={selectedTopic}
        overrideBrokerId={brokerId}
        properties={isV311 ? undefined : properties}
      />
      <PublishOptionsCard
        qos={qos}
        onQosChange={setQos}
        retain={retain}
        onRetainChange={setRetain}
      />

      {/* ── MQTT v5 Properties disclosure ── */}
      <div className="rounded-lg border border-base-300 bg-base-100">
        <button
          type="button"
          onClick={() => setShowV5Props((o) => !o)}
          className="w-full flex items-center justify-between gap-2 px-3 py-1.5 text-xs hover:bg-base-200/50 transition-colors rounded-lg"
        >
          <span className="flex items-center gap-2 font-medium text-base-content/75">
            <span>MQTT v5 Properties</span>
            {activePropCount > 0 && (
              <span className="badge badge-xs badge-primary font-mono">
                {activePropCount}
              </span>
            )}
            {isV311 && (
              <span
                className="badge badge-xs badge-ghost text-base-content/50 tooltip tooltip-right"
                data-tip="Connected broker uses MQTT 3.1.1; v5 properties are ignored"
              >
                v3.1.1 broker
              </span>
            )}
          </span>
          {showV5Props ? (
            <MdExpandLess className="text-base text-base-content/50" />
          ) : (
            <MdExpandMore className="text-base text-base-content/50" />
          )}
        </button>

        {showV5Props && (
          <div className="px-3 pb-3 pt-2 border-t border-base-200 flex flex-col gap-2.5 text-xs">
            <div className="grid grid-cols-1 sm:grid-cols-3 gap-2">
              <label className="flex flex-col gap-1">
                <span className="text-[11px] text-base-content/60">
                  Content-Type
                </span>
                <input
                  list="mqtt-v5-content-types"
                  className="input input-bordered input-xs font-mono w-full"
                  placeholder="application/json"
                  value={contentType}
                  onChange={(e) => setContentType(e.target.value)}
                />
                <datalist id="mqtt-v5-content-types">
                  {CONTENT_TYPE_PRESETS.filter((p) => p.value).map((p) => (
                    <option key={p.value} value={p.value} />
                  ))}
                </datalist>
              </label>

              <label className="flex flex-col gap-1">
                <span className="text-[11px] text-base-content/60">
                  Payload Format
                </span>
                <select
                  className="select select-bordered select-xs w-full"
                  value={payloadFormat}
                  onChange={(e) =>
                    setPayloadFormat(e.target.value as "" | "0" | "1")
                  }
                >
                  <option value="">Unspecified</option>
                  <option value="1">UTF-8 Text</option>
                  <option value="0">Binary Bytes</option>
                </select>
              </label>

              <label className="flex flex-col gap-1">
                <span className="text-[11px] text-base-content/60 flex items-center gap-1">
                  <MdAccessTime className="w-3 h-3" />
                  Expiry (TTL sec)
                </span>
                <input
                  type="number"
                  min={0}
                  className="input input-bordered input-xs font-mono w-full"
                  placeholder="60"
                  value={messageExpiry}
                  onChange={(e) => setMessageExpiry(e.target.value)}
                />
              </label>
            </div>

            {/* User Properties (custom headers) */}
            <div className="flex flex-col gap-1.5">
              <div className="flex items-center justify-between">
                <span className="text-[11px] text-base-content/60">
                  User Properties (Headers)
                </span>
                <button
                  type="button"
                  className="btn btn-xs btn-ghost gap-0.5 h-6 min-h-0"
                  onClick={() =>
                    setUserProps((prev) => [...prev, { key: "", value: "" }])
                  }
                >
                  <MdAdd className="text-sm" />
                  Add header
                </button>
              </div>
              {userProps.map((up, idx) => (
                <div key={idx} className="flex items-center gap-1.5">
                  <input
                    className="input input-bordered input-xs font-mono flex-1 min-w-0"
                    placeholder="key (e.g. trace-id)"
                    value={up.key}
                    onChange={(e) =>
                      setUserProps((prev) =>
                        prev.map((item, i) =>
                          i === idx ? { ...item, key: e.target.value } : item,
                        ),
                      )
                    }
                  />
                  <input
                    className="input input-bordered input-xs font-mono flex-1 min-w-0"
                    placeholder="value"
                    value={up.value}
                    onChange={(e) =>
                      setUserProps((prev) =>
                        prev.map((item, i) =>
                          i === idx ? { ...item, value: e.target.value } : item,
                        ),
                      )
                    }
                  />
                  <button
                    type="button"
                    className="btn btn-ghost btn-xs btn-square h-6 w-6 min-h-0 text-base-content/50 hover:text-error"
                    title="Remove header"
                    onClick={() =>
                      setUserProps((prev) => prev.filter((_, i) => i !== idx))
                    }
                  >
                    <CloseIcon className="text-sm" />
                  </button>
                </div>
              ))}
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
