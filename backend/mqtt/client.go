package mqtt

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log/slog"
	"net"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	paho5 "github.com/eclipse/paho.golang/paho"
	paho "github.com/eclipse/paho.mqtt.golang"
	"github.com/google/uuid"

	"mqtt-dashboard/models"
)

type MessageHandler func(topic string, payload []byte, qos byte, retained bool, sourcePanelID string, props *models.MessageProperties)

type pendingPublish struct {
	topic     string
	payload   string
	panelID   string
	createdAt time.Time
}

type subSpec struct {
	topic string
	qos   byte
}

const (
	publishTTL     = 5 * time.Second
	maxPendingPubs = 500
)

type MQTTManager struct {
	mu                sync.RWMutex
	connGen           uint64
	client            paho.Client // MQTT v3.1.1 client
	v5Client          v5Client    // MQTT v5.0 client
	v5Cancel          context.CancelFunc
	v5Connected       bool
	negotiatedVersion string // "5.0" | "3.1.1" | ""
	clientID          string
	status            string
	connectErr        string
	subs              map[string][]MessageHandler
	pubMu             sync.Mutex
	pendingPubs       []pendingPublish
	pendingPubsMu     sync.Mutex
}

func NewManager() *MQTTManager {
	return &MQTTManager{
		status: "DISCONNECTED",
		subs:   make(map[string][]MessageHandler),
	}
}

func buildTLSConfig(broker models.MQTTBroker) (*tls.Config, error) {
	if !broker.TLSEnabled {
		return nil, nil
	}
	tlsCfg := &tls.Config{
		InsecureSkipVerify: broker.TLSSkipVerify, //nolint:gosec // user-controlled opt-in
	}
	if broker.CACert != "" {
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM([]byte(broker.CACert)) {
			return nil, fmt.Errorf("failed to parse CA certificate")
		}
		tlsCfg.RootCAs = pool
	}
	if broker.AuthMode == "certificate" && broker.ClientCert != "" && broker.ClientKey != "" {
		cert, err := tls.X509KeyPair([]byte(broker.ClientCert), []byte(broker.ClientKey))
		if err != nil {
			return nil, fmt.Errorf("failed to parse client certificate: %w", err)
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}
	return tlsCfg, nil
}

func (m *MQTTManager) disconnectExistingLocked() (paho.Client, v5Client, context.CancelFunc) {
	m.connGen++
	oldV3 := m.client
	oldV5 := m.v5Client
	oldCancel := m.v5Cancel
	m.client = nil
	m.v5Client = nil
	m.v5Cancel = nil
	m.v5Connected = false
	m.negotiatedVersion = ""
	return oldV3, oldV5, oldCancel
}

func closeDetachedClients(oldV3 paho.Client, oldV5 v5Client, oldCancel context.CancelFunc) {
	if oldV3 != nil && oldV3.IsConnected() {
		oldV3.Disconnect(500)
	}
	if oldV5 != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_ = oldV5.Disconnect(ctx)
		cancel()
	}
	if oldCancel != nil {
		oldCancel()
	}
}

func (m *MQTTManager) Connect(broker models.MQTTBroker) error {
	m.mu.Lock()
	oldV3, oldV5, oldCancel := m.disconnectExistingLocked()
	m.setStatus("CONNECTING")

	clientID := broker.ClientID
	if clientID == "" {
		clientID = fmt.Sprintf("mqtt-dashboard-%s-%s", time.Now().Format("20060102150405"), uuid.New().String()[:8])
	}
	m.clientID = clientID
	m.mu.Unlock()

	closeDetachedClients(oldV3, oldV5, oldCancel)

	tlsCfg, err := buildTLSConfig(broker)
	if err != nil {
		m.mu.Lock()
		m.setStatus("ERROR")
		m.connectErr = err.Error()
		m.mu.Unlock()
		return err
	}

	proto, ok := models.NormalizeProtocolVersion(broker.ProtocolVersion)
	if !ok {
		proto = models.ProtocolAuto
	}

	switch proto {
	case models.ProtocolV311:
		return m.connectV311(broker, tlsCfg, clientID)
	case models.ProtocolV5:
		if err := m.connectV5(broker, tlsCfg, clientID); err != nil {
			formatted := formatV5ConnectError(err)
			slog.Error("mqtt v5 connect failed", "broker", broker.Name, "err", formatted)
			m.mu.Lock()
			m.setStatus("ERROR")
			m.connectErr = formatted
			m.mu.Unlock()
			return fmt.Errorf("connect: %s", formatted)
		}
		return nil
	default: // models.ProtocolAuto
		if err := m.connectV5(broker, tlsCfg, clientID); err != nil {
			if shouldFallbackToV311(err) {
				slog.Info("mqtt v5 rejected by broker, falling back to v3.1.1", "broker", broker.Name, "v5_err", formatV5ConnectError(err))
				return m.connectV311(broker, tlsCfg, clientID)
			}
			formatted := formatV5ConnectError(err)
			slog.Error("mqtt v5 connect failed", "broker", broker.Name, "err", formatted)
			m.mu.Lock()
			m.setStatus("ERROR")
			m.connectErr = formatted
			m.mu.Unlock()
			return fmt.Errorf("connect: %s", formatted)
		}
		return nil
	}
}

func (m *MQTTManager) connectV311(broker models.MQTTBroker, tlsCfg *tls.Config, clientID string) error {
	m.mu.Lock()
	gen := m.connGen
	scheme := "tcp"
	if broker.TLSEnabled {
		scheme = "tls"
	}
	brokerAddr := fmt.Sprintf("%s://%s", scheme, net.JoinHostPort(broker.Host, strconv.Itoa(broker.Port)))
	slog.Info("mqtt v3.1.1 connecting", "broker", broker.Name, "addr", brokerAddr)

	opts := paho.NewClientOptions().
		AddBroker(brokerAddr).
		SetClientID(clientID).
		SetConnectTimeout(10 * time.Second).
		SetAutoReconnect(true).
		SetMaxReconnectInterval(30 * time.Second).
		SetConnectionLostHandler(func(_ paho.Client, err error) {
			slog.Warn("mqtt connection lost", "err", err)
			m.mu.Lock()
			if m.connGen == gen {
				m.setStatus("DISCONNECTED")
			}
			m.mu.Unlock()
		}).
		SetOnConnectHandler(func(c paho.Client) {
			slog.Info("mqtt v3.1.1 connected", "broker", broker.Name)
			m.mu.Lock()
			if m.connGen != gen {
				m.mu.Unlock()
				return
			}
			m.setStatus("CONNECTED")
			m.connectErr = ""
			m.negotiatedVersion = models.ProtocolV311
			specs := m.collectActiveSubSpecsLocked()
			for _, spec := range specs {
				c.Subscribe(spec.topic, spec.qos, m.buildHandler(spec.topic)) //nolint
			}
			m.mu.Unlock()
		})

	if tlsCfg != nil {
		opts.SetTLSConfig(tlsCfg)
	}

	if broker.AuthMode == "password" {
		if broker.Username != "" {
			opts.SetUsername(broker.Username)
		}
		if broker.Password != "" {
			opts.SetPassword(broker.Password)
		}
	}

	client := paho.NewClient(opts)
	m.client = client
	m.mu.Unlock()

	token := client.Connect()
	if token.WaitTimeout(10*time.Second) && token.Error() != nil {
		slog.Error("mqtt connect failed", "err", token.Error())
		m.mu.Lock()
		if m.connGen == gen {
			m.setStatus("ERROR")
			m.connectErr = token.Error().Error()
		}
		m.mu.Unlock()
		return fmt.Errorf("connect: %w", token.Error())
	}
	if !client.IsConnected() {
		slog.Error("mqtt connection failed")
		m.mu.Lock()
		if m.connGen == gen {
			m.setStatus("ERROR")
			m.connectErr = "connection failed"
		}
		m.mu.Unlock()
		return fmt.Errorf("connection failed")
	}

	m.mu.Lock()
	if m.connGen == gen {
		m.setStatus("CONNECTED")
		m.connectErr = ""
		m.negotiatedVersion = models.ProtocolV311
	}
	m.mu.Unlock()
	return nil
}

// collectActiveSubSpecsLocked returns the deduplicated set of MQTT-level
// subscriptions required to cover m.subs. '#' does NOT match '$SYS/*' topics
// by MQTT spec, and '$SYS/#' covers all specific $SYS topics.
func (m *MQTTManager) collectActiveSubSpecsLocked() []subSpec {
	var specs []subSpec
	hasHash := len(m.subs["#"]) > 0
	hasSysHash := len(m.subs["$SYS/#"]) > 0

	if hasHash {
		specs = append(specs, subSpec{topic: "#", qos: 2})
	}
	if hasSysHash {
		specs = append(specs, subSpec{topic: "$SYS/#", qos: 0})
	}
	for topic, handlers := range m.subs {
		if topic == "#" || topic == "$SYS/#" || len(handlers) == 0 {
			continue
		}
		if hasHash && !isSysFilter(topic) {
			continue
		}
		if hasSysHash && isSysFilter(topic) {
			continue
		}
		qos := byte(2)
		if isSysFilter(topic) {
			qos = 0
		}
		specs = append(specs, subSpec{topic: topic, qos: qos})
	}
	return specs
}

func (m *MQTTManager) Disconnect() {
	m.mu.Lock()
	oldV3, oldV5, oldCancel := m.disconnectExistingLocked()
	m.setStatus("DISCONNECTED")
	m.mu.Unlock()

	if oldV3 != nil && oldV3.IsConnected() {
		slog.Info("mqtt disconnecting")
	} else if oldV5 != nil {
		slog.Info("mqtt v5 disconnecting")
	}
	closeDetachedClients(oldV3, oldV5, oldCancel)
}

func (m *MQTTManager) Status() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.status
}

func (m *MQTTManager) ConnectError() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.connectErr
}

func (m *MQTTManager) NegotiatedVersion() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.negotiatedVersion
}

func (m *MQTTManager) ClientID() string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clientID
}

func (m *MQTTManager) prunePendingPubsLocked(now time.Time) {
	cutoff := now.Add(-publishTTL)
	valid := m.pendingPubs[:0]
	for _, p := range m.pendingPubs {
		if p.createdAt.After(cutoff) {
			valid = append(valid, p)
		}
	}
	m.pendingPubs = valid
}

func (m *MQTTManager) trackOutgoing(topic string, payload []byte, panelID string) {
	if panelID == "" {
		return
	}
	m.pendingPubsMu.Lock()
	defer m.pendingPubsMu.Unlock()
	now := time.Now()
	m.prunePendingPubsLocked(now)

	// Cap to max capacity if needed
	if len(m.pendingPubs) >= maxPendingPubs {
		m.pendingPubs = m.pendingPubs[len(m.pendingPubs)-maxPendingPubs+1:]
	}
	m.pendingPubs = append(m.pendingPubs, pendingPublish{
		topic:     topic,
		payload:   string(payload),
		panelID:   panelID,
		createdAt: now,
	})
}

func (m *MQTTManager) matchOutgoing(topic string, payload []byte) string {
	m.pendingPubsMu.Lock()
	defer m.pendingPubsMu.Unlock()
	now := time.Now()
	m.prunePendingPubsLocked(now)
	payloadStr := string(payload)

	for i, p := range m.pendingPubs {
		if p.topic == topic && p.payload == payloadStr {
			panelID := p.panelID
			m.pendingPubs = append(m.pendingPubs[:i], m.pendingPubs[i+1:]...)
			return panelID
		}
	}
	return ""
}

func (m *MQTTManager) Publish(topic string, qos byte, retain bool, payload []byte, panelID ...string) error {
	pid := ""
	if len(panelID) > 0 {
		pid = panelID[0]
	}
	return m.PublishWithProps(topic, qos, retain, payload, pid, nil)
}

func (m *MQTTManager) PublishWithProps(topic string, qos byte, retain bool, payload []byte, panelID string, props *models.MessageProperties) error {
	m.mu.RLock()
	v5Cli := m.v5Client
	v5Up := v5Cli != nil && m.v5Connected
	v3Cli := m.client
	v3Up := v3Cli != nil && v3Cli.IsConnected()
	m.mu.RUnlock()

	if v5Up {
		ctx, cancel := context.WithTimeout(context.Background(), v5OpTimeout)
		defer cancel()
		resp, err := v5Cli.Publish(ctx, &paho5.Publish{
			Topic:      topic,
			QoS:        qos,
			Retain:     retain,
			Payload:    payload,
			Properties: toPahoV5Properties(panelID, props),
		})
		if err != nil {
			return err
		}
		if resp != nil && resp.ReasonCode >= 0x80 {
			reasonStr := ""
			if resp.Properties != nil {
				reasonStr = resp.Properties.ReasonString
			}
			return fmt.Errorf("MQTT 5.0 publish rejected: %s", formatPubackReason(resp.ReasonCode, reasonStr))
		}
		return nil
	}

	if !v3Up {
		return fmt.Errorf("not connected")
	}

	m.pubMu.Lock()
	if panelID != "" {
		m.trackOutgoing(topic, payload, panelID)
	}
	token := v3Cli.Publish(topic, qos, retain, payload)
	m.pubMu.Unlock()

	if !token.WaitTimeout(5 * time.Second) {
		return fmt.Errorf("publish timed out")
	}
	return token.Error()
}

func (m *MQTTManager) Subscribe(topic string, handler MessageHandler) error {
	m.mu.Lock()
	wasEmpty := len(m.subs[topic]) == 0
	m.subs[topic] = append(m.subs[topic], handler)

	v5Cli := m.v5Client
	v5Up := v5Cli != nil && m.v5Connected
	v3Cli := m.client
	v3Up := v3Cli != nil && v3Cli.IsConnected()

	if !wasEmpty || (!v5Up && !v3Up) {
		m.mu.Unlock()
		return nil
	}

	slog.Debug("mqtt subscribe", "topic", topic)
	var unsubTopics []string
	var subTopic string
	var subQoS byte

	if topic == "#" {
		// '#' now covers non-$SYS topics. Keep $SYS subscriptions because '#'
		// does not match reserved '$' topics.
		for t := range m.subs {
			if t != "#" && !isSysFilter(t) {
				unsubTopics = append(unsubTopics, t)
			}
		}
		subTopic = "#"
		subQoS = 2
	} else if topic == "$SYS/#" {
		// '$SYS/#' covers all $SYS topics. Unsubscribe specific $SYS MQTT
		// subscriptions to avoid overlapping deliveries.
		for t := range m.subs {
			if t != "$SYS/#" && isSysFilter(t) {
				unsubTopics = append(unsubTopics, t)
			}
		}
		subTopic = "$SYS/#"
		subQoS = 0
	} else {
		// Specific topic: skip MQTT subscribe only if '#' or '$SYS/#' can cover it.
		if len(m.subs["#"]) > 0 && !isSysFilter(topic) {
			m.mu.Unlock()
			return nil
		}
		if len(m.subs["$SYS/#"]) > 0 && isSysFilter(topic) {
			m.mu.Unlock()
			return nil
		}
		subTopic = topic
		subQoS = 2
		if isSysFilter(topic) {
			subQoS = 0
		}
	}

	if v3Up {
		for _, t := range unsubTopics {
			v3Cli.Unsubscribe(t) //nolint
		}
		token := v3Cli.Subscribe(subTopic, subQoS, m.buildHandler(subTopic))
		m.mu.Unlock()
		if !token.WaitTimeout(5 * time.Second) {
			return fmt.Errorf("subscribe timed out")
		}
		return token.Error()
	}

	// MQTT v5 subscribe outside mutex to avoid deadlocking with callbacks.
	m.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), v5OpTimeout)
	defer cancel()
	if len(unsubTopics) > 0 {
		_, _ = v5Cli.Unsubscribe(ctx, &paho5.Unsubscribe{Topics: unsubTopics})
	}
	sa, err := v5Cli.Subscribe(ctx, &paho5.Subscribe{
		Subscriptions: []paho5.SubscribeOptions{
			{
				Topic:             subTopic,
				QoS:               subQoS,
				RetainAsPublished: true,
			},
		},
	})
	if err != nil {
		return err
	}
	if sa != nil {
		reasonStr := ""
		if sa.Properties != nil {
			reasonStr = sa.Properties.ReasonString
		}
		for _, code := range sa.Reasons {
			if code >= 0x80 {
				return fmt.Errorf("MQTT 5.0 subscribe rejected: %s", formatSubackReason(code, reasonStr))
			}
		}
	}
	return nil
}

func (m *MQTTManager) Unsubscribe(topic string, handler MessageHandler) {
	m.mu.Lock()

	handlers, ok := m.subs[topic]
	if !ok || len(handlers) == 0 {
		m.mu.Unlock()
		return
	}

	targetIdx := -1
	if handler != nil {
		targetPtr := reflect.ValueOf(handler).Pointer()
		for i := len(handlers) - 1; i >= 0; i-- {
			if handlers[i] != nil && reflect.ValueOf(handlers[i]).Pointer() == targetPtr {
				targetIdx = i
				break
			}
		}
	}

	if targetIdx >= 0 {
		handlers = append(handlers[:targetIdx], handlers[targetIdx+1:]...)
	} else if handler == nil {
		handlers = handlers[:len(handlers)-1]
	} else {
		// Handler was specified but not found in slice: do not remove other handlers
		m.mu.Unlock()
		return
	}

	if len(handlers) > 0 {
		m.subs[topic] = handlers
		m.mu.Unlock()
		return
	}

	// Last handler for this topic removed.
	delete(m.subs, topic)

	v5Cli := m.v5Client
	v5Up := v5Cli != nil && m.v5Connected
	v3Cli := m.client
	v3Up := v3Cli != nil && v3Cli.IsConnected()
	if !v5Up && !v3Up {
		m.mu.Unlock()
		return
	}

	var unsubTopic string
	var restoreSubs []subSpec

	if topic == "#" {
		// '#' removed — restore individual MQTT subscriptions for remaining specific topics.
		unsubTopic = "#"
		for t, hs := range m.subs {
			if len(hs) > 0 {
				if isSysFilter(t) && t != "$SYS/#" && len(m.subs["$SYS/#"]) > 0 {
					continue
				}
				qos := byte(2)
				if isSysFilter(t) {
					qos = 0
				}
				restoreSubs = append(restoreSubs, subSpec{topic: t, qos: qos})
			}
		}
	} else if topic == "$SYS/#" {
		// '$SYS/#' removed — restore individual $SYS MQTT subscriptions.
		unsubTopic = "$SYS/#"
		for t, hs := range m.subs {
			if len(hs) > 0 && isSysFilter(t) && t != "$SYS/#" {
				restoreSubs = append(restoreSubs, subSpec{topic: t, qos: 0})
			}
		}
	} else {
		// Specific topic: only unsubscribe from MQTT if it's not covered by '#' or '$SYS/#'.
		if len(m.subs["#"]) > 0 && !isSysFilter(topic) {
			m.mu.Unlock()
			return // covered by '#'
		}
		if len(m.subs["$SYS/#"]) > 0 && isSysFilter(topic) {
			m.mu.Unlock()
			return // covered by '$SYS/#'
		}
		unsubTopic = topic
	}

	if v3Up {
		v3Cli.Unsubscribe(unsubTopic) //nolint
		for _, spec := range restoreSubs {
			v3Cli.Subscribe(spec.topic, spec.qos, m.buildHandler(spec.topic)) //nolint
		}
		m.mu.Unlock()
		return
	}

	// MQTT v5 unsubscribe/resubscribe outside mutex.
	m.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), v5OpTimeout)
	defer cancel()
	_, _ = v5Cli.Unsubscribe(ctx, &paho5.Unsubscribe{Topics: []string{unsubTopic}})
	if len(restoreSubs) > 0 {
		opts := make([]paho5.SubscribeOptions, 0, len(restoreSubs))
		for _, spec := range restoreSubs {
			opts = append(opts, paho5.SubscribeOptions{
				Topic:             spec.topic,
				QoS:               spec.qos,
				RetainAsPublished: true,
			})
		}
		_, _ = v5Cli.Subscribe(ctx, &paho5.Subscribe{Subscriptions: opts})
	}
}

func isSysFilter(topic string) bool {
	return strings.HasPrefix(topic, "$SYS/") || topic == "$SYS/#"
}

// buildHandler returns a paho v3.1.1 handler for the given subscription topic.
// When topic is "#" or "$SYS/#", it additionally dispatches to handlers
// registered under the specific incoming topic — because those specific topics
// have no MQTT-level subscription while the wildcard is active, preventing
// overlapping broker deliveries.
func (m *MQTTManager) buildHandler(topic string) paho.MessageHandler {
	return func(_ paho.Client, msg paho.Message) {
		msgTopic := msg.Topic()
		m.mu.RLock()

		// Paho's '#' route matches $SYS topics at the client level even though
		// the MQTT broker excludes them from '#' delivery. When '$SYS/#' is
		// also subscribed, let that handler process $SYS messages to avoid
		// double dispatch.
		if topic == "#" && strings.HasPrefix(msgTopic, "$SYS/") && len(m.subs["$SYS/#"]) > 0 {
			m.mu.RUnlock()
			return
		}

		handlers := make([]MessageHandler, len(m.subs[topic]))
		copy(handlers, m.subs[topic])
		var specificHandlers []MessageHandler
		if (topic == "#" || topic == "$SYS/#") && msgTopic != topic {
			if hs := m.subs[msgTopic]; len(hs) > 0 {
				specificHandlers = make([]MessageHandler, len(hs))
				copy(specificHandlers, hs)
			}
			// Also dispatch to sub-wildcard pattern handlers (e.g. "sensors/#",
			// "home/+/status") whose MQTT-level subscription was intentionally
			// skipped because the global "#" or "$SYS/#" already covers them.
			for t, hs := range m.subs {
				if t == topic || t == msgTopic || len(hs) == 0 || !HasWildcard(t) {
					continue
				}
				if TopicMatches(t, msgTopic) {
					specificHandlers = append(specificHandlers, hs...)
				}
			}
		}
		m.mu.RUnlock()
		qos := msg.Qos()
		retained := msg.Retained()
		sourcePanelID := m.matchOutgoing(msgTopic, msg.Payload())
		for _, h := range handlers {
			h(msgTopic, msg.Payload(), qos, retained, sourcePanelID, nil)
		}
		for _, h := range specificHandlers {
			h(msgTopic, msg.Payload(), qos, retained, sourcePanelID, nil)
		}
	}
}

func (m *MQTTManager) setStatus(s string) {
	m.status = s
}
