package models

import "encoding/json"

// MQTT protocol version modes configured per broker.
const (
	ProtocolAuto = "auto"  // Try MQTT 5.0, automatically fall back to MQTT 3.1.1
	ProtocolV5   = "5.0"   // Strict MQTT 5.0
	ProtocolV311 = "3.1.1" // Legacy MQTT 3.1.1
)

// NormalizeProtocolVersion validates and normalizes a protocol version string.
// Empty string defaults to ProtocolAuto. Returns ("", false) for invalid values.
func NormalizeProtocolVersion(v string) (string, bool) {
	switch v {
	case "", ProtocolAuto:
		return ProtocolAuto, true
	case ProtocolV5, "5":
		return ProtocolV5, true
	case ProtocolV311, "3.1", "3":
		return ProtocolV311, true
	default:
		return "", false
	}
}

// UserProperty represents an MQTT v5 key-value metadata header.
// MQTT v5 permits duplicate keys, so a slice preserves wire semantics.
type UserProperty struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// MessageProperties holds optional MQTT v5 PUBLISH properties.
type MessageProperties struct {
	ContentType     string         `json:"content_type,omitempty"`
	PayloadFormat   *byte          `json:"payload_format,omitempty"` // 0 = bytes, 1 = UTF-8 text
	MessageExpiry   *uint32        `json:"message_expiry,omitempty"` // TTL in seconds
	ResponseTopic   string         `json:"response_topic,omitempty"`
	CorrelationData string         `json:"correlation_data,omitempty"`
	UserProperties  []UserProperty `json:"user_properties,omitempty"`
}

// IsEmpty reports whether all MQTT v5 property fields are unset.
func (p *MessageProperties) IsEmpty() bool {
	if p == nil {
		return true
	}
	return p.ContentType == "" &&
		p.PayloadFormat == nil &&
		p.MessageExpiry == nil &&
		p.ResponseTopic == "" &&
		p.CorrelationData == "" &&
		len(p.UserProperties) == 0
}

type MQTTBroker struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	Host              string `json:"host"`
	Port              int    `json:"port"`
	ClientID          string `json:"client_id"`
	Username          string `json:"username"`
	Password          string `json:"-"` // never serialized to client
	IsEnabled         bool   `json:"is_enabled"`
	SortOrder         int    `json:"sort_order"`
	Status            string `json:"status,omitempty"`             // runtime field, not stored in DB
	StatusError       string `json:"status_error,omitempty"`       // last connection error, runtime only
	ProtocolVersion   string `json:"protocol_version"`             // "auto" | "5.0" | "3.1.1"
	NegotiatedVersion string `json:"negotiated_version,omitempty"` // runtime field: "5.0" | "3.1.1" when connected

	// Authentication mode: "none" | "password" | "certificate"
	AuthMode string `json:"auth_mode"`

	// TLS configuration
	TLSEnabled    bool   `json:"tls_enabled"`
	TLSSkipVerify bool   `json:"tls_skip_verify"`
	CACert        string `json:"-"` // PEM content, never serialized
	ClientCert    string `json:"-"` // PEM content, never serialized
	ClientKey     string `json:"-"` // PEM content, never serialized

	// Presence indicators (no sensitive content)
	HasCACert     bool `json:"has_ca_cert"`
	HasClientCert bool `json:"has_client_cert"`
}

type Dashboard struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
}

type ImportPanel struct {
	Title      string          `json:"title"`
	PanelType  string          `json:"panel_type"`
	X          int             `json:"x"`
	Y          int             `json:"y"`
	W          int             `json:"w"`
	H          int             `json:"h"`
	ConfigJSON json.RawMessage `json:"config_json"`
	BrokerID   string          `json:"broker_id,omitempty"`
	BrokerName string          `json:"broker_name,omitempty"`
}

type DashboardImportPayload struct {
	ID      string        `json:"id,omitempty"`
	Type    string        `json:"type,omitempty"`
	Version int           `json:"version,omitempty"`
	Name    string        `json:"name"`
	Panels  []ImportPanel `json:"panels"`
}

type DashboardPanel struct {
	ID          string          `json:"id"`
	DashboardID string          `json:"dashboard_id"`
	Title       string          `json:"title"`
	PanelType   string          `json:"panel_type"`
	X           int             `json:"x"`
	Y           int             `json:"y"`
	W           int             `json:"w"`
	H           int             `json:"h"`
	ConfigJSON  json.RawMessage `json:"config_json"`
	BrokerID    string          `json:"broker_id"`
}

type BatchLayoutUpdate struct {
	Panels []PanelPosition `json:"panels"`
}

type PanelPosition struct {
	ID string `json:"id"`
	X  int    `json:"x"`
	Y  int    `json:"y"`
	W  int    `json:"w"`
	H  int    `json:"h"`
}

type AppSettings struct {
	RetentionPeriodHours int    `json:"retention_period_hours"`
	SaveSysTopics        bool   `json:"save_sys_topics"`
	MCPEnabled           bool   `json:"mcp_enabled"`
	MCPToken             string `json:"mcp_token,omitempty"`
}

type MQTTHistoryRecord struct {
	ID                int                `json:"id"`
	BrokerID          string             `json:"broker_id"`
	Topic             string             `json:"topic"`
	Payload           string             `json:"payload"`
	Timestamp         string             `json:"timestamp"`
	QoS               int                `json:"qos"`
	Retained          bool               `json:"retained"`
	SourcePanelID     string             `json:"source_panel_id,omitempty"`
	SourcePanelTitle  string             `json:"source_panel_title,omitempty"`
	SourceDashboardID string             `json:"source_dashboard_id,omitempty"`
	Properties        *MessageProperties `json:"properties,omitempty"`
}

type BrokerStats struct {
	Version            string `json:"version"`
	Uptime             int64  `json:"uptime"` // seconds
	ClientsConnected   int    `json:"clients_connected"`
	MessagesSent       int64  `json:"messages_sent"`
	MessagesReceived   int64  `json:"messages_received"`
	Messages5mSent     int64  `json:"messages_5m_sent"`
	Messages5mReceived int64  `json:"messages_5m_received"`
	MemoryUsed         int64  `json:"memory_used"` // bytes
	MemoryMax          int64  `json:"memory_max"`  // bytes
	UpdatedAt          string `json:"updated_at"`  // ISO 8601 timestamp
}
