package mqtt

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/packets"
	paho5 "github.com/eclipse/paho.golang/paho"

	"mqtt-dashboard/models"
)

// PanelIDUserProperty is the MQTT v5 user property key used to carry native
// dashboard panel attribution across broker deliveries without heuristics.
const PanelIDUserProperty = "x-mqtt-dashboard-panel-id"

// v5Client abstracts *autopaho.ConnectionManager for unit testing.
type v5Client interface {
	Publish(ctx context.Context, p *paho5.Publish) (*paho5.PublishResponse, error)
	Subscribe(ctx context.Context, s *paho5.Subscribe) (*paho5.Suback, error)
	Unsubscribe(ctx context.Context, u *paho5.Unsubscribe) (*paho5.Unsuback, error)
	Disconnect(ctx context.Context) error
	Done() <-chan struct{}
}

var _ v5Client = (*autopaho.ConnectionManager)(nil)

const (
	v5ConnectTimeout = 10 * time.Second
	v5OpTimeout      = 5 * time.Second
	base64Prefix     = "base64:"
)

func toPahoV5Properties(panelID string, props *models.MessageProperties) *paho5.PublishProperties {
	if panelID == "" && props.IsEmpty() {
		return nil
	}

	out := &paho5.PublishProperties{}
	if props != nil {
		out.ContentType = props.ContentType
		if props.PayloadFormat != nil {
			pf := *props.PayloadFormat
			out.PayloadFormat = &pf
		}
		if props.MessageExpiry != nil {
			exp := *props.MessageExpiry
			out.MessageExpiry = &exp
		}
		out.ResponseTopic = props.ResponseTopic
		if props.CorrelationData != "" {
			if strings.HasPrefix(props.CorrelationData, base64Prefix) {
				if raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(props.CorrelationData, base64Prefix)); err == nil {
					out.CorrelationData = raw
				} else {
					out.CorrelationData = []byte(props.CorrelationData)
				}
			} else {
				out.CorrelationData = []byte(props.CorrelationData)
			}
		}
		for _, up := range props.UserProperties {
			if up.Key == "" {
				continue
			}
			// Avoid duplicating the internal attribution header when panelID is set.
			if panelID != "" && up.Key == PanelIDUserProperty {
				continue
			}
			out.User.Add(up.Key, up.Value)
		}
	}
	if panelID != "" {
		out.User.Add(PanelIDUserProperty, panelID)
	}
	return out
}

func fromPahoV5Properties(props *paho5.PublishProperties) (string, *models.MessageProperties) {
	if props == nil {
		return "", nil
	}

	var sourcePanelID string
	out := &models.MessageProperties{
		ContentType:   props.ContentType,
		ResponseTopic: props.ResponseTopic,
	}

	if props.PayloadFormat != nil {
		pf := *props.PayloadFormat
		out.PayloadFormat = &pf
	}
	if props.MessageExpiry != nil {
		exp := *props.MessageExpiry
		out.MessageExpiry = &exp
	}
	if len(props.CorrelationData) > 0 {
		if utf8.Valid(props.CorrelationData) {
			out.CorrelationData = string(props.CorrelationData)
		} else {
			out.CorrelationData = base64Prefix + base64.StdEncoding.EncodeToString(props.CorrelationData)
		}
	}
	for _, up := range props.User {
		if up.Key == PanelIDUserProperty {
			if sourcePanelID == "" {
				sourcePanelID = up.Value
			}
			continue
		}
		out.UserProperties = append(out.UserProperties, models.UserProperty{
			Key:   up.Key,
			Value: up.Value,
		})
	}

	if out.IsEmpty() {
		return sourcePanelID, nil
	}
	return sourcePanelID, out
}

func formatConnackReason(code byte, reasonString string) string {
	label := (&packets.Connack{ReasonCode: code}).Reason()
	if label == "" {
		label = "Unknown error"
	}
	if reasonString != "" {
		return fmt.Sprintf("%s (0x%02X): %s", label, code, reasonString)
	}
	return fmt.Sprintf("%s (0x%02X)", label, code)
}

func formatDisconnectReason(code byte, reasonString string) string {
	label := (&packets.Disconnect{ReasonCode: code}).Reason()
	if label == "" {
		label = "Disconnected"
	}
	if reasonString != "" {
		return fmt.Sprintf("%s (0x%02X): %s", label, code, reasonString)
	}
	return fmt.Sprintf("%s (0x%02X)", label, code)
}

func formatPubackReason(code byte, reasonString string) string {
	label := pubackReasonLabel(code)
	if reasonString != "" {
		return fmt.Sprintf("%s (0x%02X): %s", label, code, reasonString)
	}
	return fmt.Sprintf("%s (0x%02X)", label, code)
}

func pubackReasonLabel(code byte) string {
	switch code {
	case packets.PubackSuccess:
		return "Success"
	case packets.PubackNoMatchingSubscribers:
		return "No matching subscribers"
	case packets.PubackUnspecifiedError:
		return "Unspecified error"
	case packets.PubackImplementationSpecificError:
		return "Implementation specific error"
	case packets.PubackNotAuthorized:
		return "Not authorized"
	case packets.PubackTopicNameInvalid:
		return "Topic name invalid"
	case packets.PubackPacketIdentifierInUse:
		return "Packet identifier in use"
	case packets.PubackQuotaExceeded:
		return "Quota exceeded"
	case packets.PubackPayloadFormatInvalid:
		return "Payload format invalid"
	default:
		return "Publish rejected"
	}
}

func formatSubackReason(code byte, reasonString string) string {
	label := subackReasonLabel(code)
	if reasonString != "" {
		return fmt.Sprintf("%s (0x%02X): %s", label, code, reasonString)
	}
	return fmt.Sprintf("%s (0x%02X)", label, code)
}

func subackReasonLabel(code byte) string {
	switch code {
	case packets.SubackGrantedQoS0:
		return "Granted QoS 0"
	case packets.SubackGrantedQoS1:
		return "Granted QoS 1"
	case packets.SubackGrantedQoS2:
		return "Granted QoS 2"
	case packets.SubackUnspecifiederror:
		return "Unspecified error"
	case packets.SubackImplementationspecificerror:
		return "Implementation specific error"
	case packets.SubackNotauthorized:
		return "Not authorized"
	case packets.SubackTopicFilterinvalid:
		return "Topic filter invalid"
	case packets.SubackPacketIdentifierinuse:
		return "Packet identifier in use"
	case packets.SubackQuotaexceeded:
		return "Quota exceeded"
	case packets.SubackSharedSubscriptionnotsupported:
		return "Shared subscriptions not supported"
	case packets.SubackSubscriptionIdentifiersnotsupported:
		return "Subscription identifiers not supported"
	case packets.SubackWildcardsubscriptionsnotsupported:
		return "Wildcard subscriptions not supported"
	default:
		return "Subscribe rejected"
	}
}

func formatV5ConnectError(err error) string {
	if err == nil {
		return ""
	}
	var connackErr *autopaho.ConnackError
	if errors.As(err, &connackErr) {
		return fmt.Sprintf("MQTT 5.0 connect rejected: %s", formatConnackReason(connackErr.ReasonCode, connackErr.Reason))
	}
	return err.Error()
}

// shouldFallbackToV311 returns true when an MQTT 5.0 connect error indicates
// the broker likely only supports MQTT 3.1.1 rather than a network, TLS, or
// MQTT 5.0 authentication/policy error.
func shouldFallbackToV311(err error) bool {
	if err == nil {
		return false
	}

	var connackErr *autopaho.ConnackError
	if errors.As(err, &connackErr) {
		switch connackErr.ReasonCode {
		case packets.ConnackUnsupportedProtocolVersion,
			packets.ConnackProtocolError,
			packets.ConnackMalformedPacket:
			return true
		default:
			// Broker spoke valid MQTT 5.0 (e.g. bad credentials, not authorized, banned).
			return false
		}
	}

	// Do not fall back on network/DNS/TLS handshake failures or timeouts —
	// those will fail identically on v3.1.1 and would double the error latency.
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, syscall.ECONNREFUSED) {
		return false
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return false
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) && opErr.Op == "dial" {
		return false
	}
	var unknownAuth x509.UnknownAuthorityError
	var certInvalid x509.CertificateInvalidError
	var hostErr x509.HostnameError
	var tlsRecordErr tls.RecordHeaderError
	if errors.As(err, &unknownAuth) || errors.As(err, &certInvalid) || errors.As(err, &hostErr) || errors.As(err, &tlsRecordErr) {
		return false
	}

	// Legacy v3.1.1 brokers either send a 4-byte CONNACK (causing EOF while
	// paho.golang unpacks v5 properties) or close/reset the TCP connection.
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) {
		return true
	}

	msg := strings.ToLower(err.Error())
	for _, needle := range []string{
		"eof",
		"connection reset",
		"unsupported protocol",
		"unacceptable protocol",
		"protocol version",
		"failed to unpack",
		"malformed",
	} {
		if strings.Contains(msg, needle) {
			return true
		}
	}
	return false
}

func (m *MQTTManager) connectV5(broker models.MQTTBroker, tlsCfg *tls.Config, clientID string) error {
	scheme := "mqtt"
	if broker.TLSEnabled {
		scheme = "tls"
	}
	brokerURL, err := url.Parse(fmt.Sprintf("%s://%s", scheme, net.JoinHostPort(broker.Host, strconv.Itoa(broker.Port))))
	if err != nil {
		return fmt.Errorf("invalid broker address: %w", err)
	}

	slog.Info("mqtt v5 connecting", "broker", broker.Name, "addr", brokerURL.String())

	v5Ctx, v5Cancel := context.WithCancel(context.Background())
	initialCh := make(chan error, 1)
	var initialOnce sync.Once
	var cm *autopaho.ConnectionManager

	m.mu.Lock()
	gen := m.connGen
	m.v5Cancel = v5Cancel
	m.v5Connected = false
	m.mu.Unlock()

	cfg := autopaho.ClientConfig{
		ServerUrls:                    []*url.URL{brokerURL},
		TlsCfg:                        tlsCfg,
		KeepAlive:                     30,
		CleanStartOnInitialConnection: true,
		ConnectTimeout:                v5ConnectTimeout,
		ReconnectBackoff:              autopaho.NewExponentialBackoff(1*time.Second, 30*time.Second, 2*time.Second, 2.0),
		OnConnectionUp: func(connMgr *autopaho.ConnectionManager, connack *paho5.Connack) {
			slog.Info("mqtt v5 connected", "broker", broker.Name)
			m.mu.Lock()
			if m.connGen != gen {
				m.mu.Unlock()
				return
			}
			m.v5Connected = true
			m.setStatus("CONNECTED")
			m.connectErr = ""
			m.negotiatedVersion = models.ProtocolV5
			subSpecs := m.collectActiveSubSpecsLocked()
			m.mu.Unlock()

			initialOnce.Do(func() { initialCh <- nil })

			if len(subSpecs) > 0 {
				go func() {
					subCtx, cancel := context.WithTimeout(v5Ctx, v5OpTimeout)
					defer cancel()
					opts := make([]paho5.SubscribeOptions, 0, len(subSpecs))
					for _, spec := range subSpecs {
						opts = append(opts, paho5.SubscribeOptions{
							Topic:             spec.topic,
							QoS:               spec.qos,
							RetainAsPublished: true,
						})
					}
					sa, subErr := connMgr.Subscribe(subCtx, &paho5.Subscribe{Subscriptions: opts})
					if subErr != nil {
						slog.Warn("mqtt v5 resubscribe failed", "broker", broker.Name, "err", subErr)
						return
					}
					if sa != nil {
						reasonStr := ""
						if sa.Properties != nil {
							reasonStr = sa.Properties.ReasonString
						}
						for i, code := range sa.Reasons {
							if code >= 0x80 && i < len(opts) {
								slog.Warn("mqtt v5 resubscribe rejected", "broker", broker.Name, "topic", opts[i].Topic, "reason", formatSubackReason(code, reasonStr))
							}
						}
					}
				}()
			}
		},
		OnConnectionDown: func() bool {
			slog.Warn("mqtt v5 connection lost", "broker", broker.Name)
			m.mu.Lock()
			if m.connGen == gen {
				m.v5Connected = false
				m.setStatus("DISCONNECTED")
			}
			m.mu.Unlock()
			return true
		},
		OnConnectError: func(err error) {
			formatted := formatV5ConnectError(err)
			slog.Warn("mqtt v5 connect error", "broker", broker.Name, "err", formatted)
			initialOnce.Do(func() { initialCh <- err })
			m.mu.Lock()
			if m.connGen == gen && !m.v5Connected {
				m.connectErr = formatted
			}
			m.mu.Unlock()
		},
		ClientConfig: paho5.ClientConfig{
			ClientID:      clientID,
			PacketTimeout: v5OpTimeout,
			OnPublishReceived: []func(paho5.PublishReceived) (bool, error){
				func(pr paho5.PublishReceived) (bool, error) {
					m.handleV5Message(pr.Packet)
					return true, nil
				},
			},
			OnServerDisconnect: func(d *paho5.Disconnect) {
				reasonStr := ""
				if d.Properties != nil {
					reasonStr = d.Properties.ReasonString
				}
				reason := formatDisconnectReason(d.ReasonCode, reasonStr)
				slog.Warn("mqtt v5 server disconnect", "broker", broker.Name, "reason", reason)
				m.mu.Lock()
				if m.connGen == gen {
					m.connectErr = fmt.Sprintf("Server disconnected: %s", reason)
				}
				m.mu.Unlock()
			},
		},
	}

	if broker.AuthMode == "password" {
		if broker.Username != "" {
			cfg.ConnectUsername = broker.Username
		}
		if broker.Password != "" {
			cfg.ConnectPassword = []byte(broker.Password)
		}
	}

	cm, err = autopaho.NewConnection(v5Ctx, cfg)
	if err != nil {
		v5Cancel()
		m.mu.Lock()
		if m.connGen == gen {
			m.v5Cancel = nil
		}
		m.mu.Unlock()
		return err
	}

	m.mu.Lock()
	if m.connGen == gen {
		m.v5Client = cm
	} else {
		// Superseded before NewConnection returned.
		v5Cancel()
		m.mu.Unlock()
		return context.Canceled
	}
	m.mu.Unlock()

	select {
	case connErr := <-initialCh:
		if connErr == nil {
			return nil
		}
		v5Cancel()
		m.mu.Lock()
		if m.connGen == gen {
			m.v5Client = nil
			m.v5Cancel = nil
			m.v5Connected = false
		}
		m.mu.Unlock()
		return connErr
	case <-time.After(v5ConnectTimeout):
		v5Cancel()
		m.mu.Lock()
		if m.connGen == gen {
			m.v5Client = nil
			m.v5Cancel = nil
			m.v5Connected = false
		}
		m.mu.Unlock()
		return context.DeadlineExceeded
	}
}

func (m *MQTTManager) handleV5Message(pub *paho5.Publish) {
	if pub == nil {
		return
	}
	msgTopic := pub.Topic
	sourcePanelID, props := fromPahoV5Properties(pub.Properties)
	if sourcePanelID == "" {
		sourcePanelID = m.matchOutgoing(msgTopic, pub.Payload)
	}

	m.mu.RLock()
	var matched []MessageHandler
	isSys := strings.HasPrefix(msgTopic, "$SYS/")
	if isSys {
		if hs := m.subs["$SYS/#"]; len(hs) > 0 {
			matched = append(matched, hs...)
		}
		if msgTopic != "$SYS/#" {
			if hs := m.subs[msgTopic]; len(hs) > 0 {
				matched = append(matched, hs...)
			}
			for t, hs := range m.subs {
				if t == "$SYS/#" || t == "#" || t == msgTopic || len(hs) == 0 || !HasWildcard(t) || !isSysFilter(t) {
					continue
				}
				if TopicMatches(t, msgTopic) {
					matched = append(matched, hs...)
				}
			}
		}
	} else {
		if hs := m.subs["#"]; len(hs) > 0 {
			matched = append(matched, hs...)
		}
		if msgTopic != "#" {
			if hs := m.subs[msgTopic]; len(hs) > 0 {
				matched = append(matched, hs...)
			}
			for t, hs := range m.subs {
				if t == "#" || t == "$SYS/#" || t == msgTopic || len(hs) == 0 || !HasWildcard(t) || isSysFilter(t) {
					continue
				}
				if TopicMatches(t, msgTopic) {
					matched = append(matched, hs...)
				}
			}
		}
	}
	m.mu.RUnlock()

	for _, h := range matched {
		h(msgTopic, pub.Payload, pub.QoS, pub.Retain, sourcePanelID, props)
	}
}
