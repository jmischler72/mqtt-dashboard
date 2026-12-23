package mqtt

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/packets"
	paho5 "github.com/eclipse/paho.golang/paho"

	"mqtt-dashboard/models"
)

// mockV5Client implements v5Client for unit testing error/reason code paths.
type mockV5Client struct {
	pubResp *paho5.PublishResponse
	pubErr  error
	subResp *paho5.Suback
	subErr  error
	lastPub *paho5.Publish
	doneCh  chan struct{}
}

func (m *mockV5Client) Publish(_ context.Context, p *paho5.Publish) (*paho5.PublishResponse, error) {
	m.lastPub = p
	return m.pubResp, m.pubErr
}
func (m *mockV5Client) Subscribe(_ context.Context, _ *paho5.Subscribe) (*paho5.Suback, error) {
	return m.subResp, m.subErr
}
func (m *mockV5Client) Unsubscribe(_ context.Context, _ *paho5.Unsubscribe) (*paho5.Unsuback, error) {
	return &paho5.Unsuback{}, nil
}
func (m *mockV5Client) Disconnect(_ context.Context) error { return nil }
func (m *mockV5Client) Done() <-chan struct{} {
	if m.doneCh == nil {
		ch := make(chan struct{})
		close(ch)
		return ch
	}
	return m.doneCh
}

// testBrokerMode controls how the in-process TCP mock MQTT broker responds to CONNECT.
type testBrokerMode int

const (
	modeV5Accept testBrokerMode = iota
	modeV311OnlyLegacyConnack
	modeV311OnlyV5Unsupported
	modeV311OnlyCloseOnV5
	modeV5RejectAuth
)

// startMockMQTTBroker spins up a minimal in-process TCP MQTT broker that speaks
// real MQTT 5.0 and/or MQTT 3.1.1 wire packets so Connect/fallback/Publish/Subscribe
// are tested end-to-end over real sockets.
func startMockMQTTBroker(t *testing.T, mode testBrokerMode) (string, int, func()) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			wg.Add(1)
			go func(c net.Conn) {
				defer wg.Done()
				defer c.Close()
				serveMockMQTTConn(c, mode)
			}(conn)
		}
	}()

	host, portStr, _ := net.SplitHostPort(ln.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return host, port, func() {
		_ = ln.Close()
		wg.Wait()
	}
}

func readFixedHeaderAndBody(r io.Reader) (byte, []byte, error) {
	var hdr [1]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, nil, err
	}
	// Decode variable byte integer remaining length.
	var mult int = 1
	var remLen int
	for i := 0; i < 4; i++ {
		var b [1]byte
		if _, err := io.ReadFull(r, b[:]); err != nil {
			return 0, nil, err
		}
		remLen += int(b[0]&0x7F) * mult
		if b[0]&0x80 == 0 {
			break
		}
		mult *= 128
	}
	body := make([]byte, remLen)
	if remLen > 0 {
		if _, err := io.ReadFull(r, body); err != nil {
			return 0, nil, err
		}
	}
	return hdr[0], body, nil
}

func serveMockMQTTConn(conn net.Conn, mode testBrokerMode) {
	_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
	firstByte, body, err := readFixedHeaderAndBody(conn)
	if err != nil || (firstByte>>4) != packets.CONNECT {
		return
	}
	// Parse protocol level: 2-byte proto name len + proto name + 1-byte level.
	if len(body) < 3 {
		return
	}
	nameLen := int(body[0])<<8 | int(body[1])
	if len(body) < 2+nameLen+1 {
		return
	}
	protoLevel := body[2+nameLen]

	if protoLevel == 5 {
		switch mode {
		case modeV311OnlyLegacyConnack:
			// Standard MQTT 3.1.1 4-byte CONNACK with return code 0x01 (Unacceptable protocol version)
			_, _ = conn.Write([]byte{0x20, 0x02, 0x00, 0x01})
			return
		case modeV311OnlyV5Unsupported:
			ca := &packets.Connack{
				ReasonCode: packets.ConnackUnsupportedProtocolVersion,
				Properties: &packets.Properties{ReasonString: "MQTT 5 not enabled"},
			}
			_, _ = ca.WriteTo(conn)
			return
		case modeV311OnlyCloseOnV5:
			return
		case modeV5RejectAuth:
			ca := &packets.Connack{
				ReasonCode: packets.ConnackBadUsernameOrPassword,
				Properties: &packets.Properties{ReasonString: "invalid credentials"},
			}
			_, _ = ca.WriteTo(conn)
			return
		case modeV5Accept:
			ca := &packets.Connack{
				ReasonCode: packets.ConnackSuccess,
				Properties: &packets.Properties{},
			}
			_, _ = ca.WriteTo(conn)
			serveV5Session(conn)
			return
		}
	}

	if protoLevel == 4 {
		// MQTT 3.1.1 CONNACK Accepted
		_, _ = conn.Write([]byte{0x20, 0x02, 0x00, 0x00})
		serveV311Session(conn)
	}
}

func serveV5Session(conn net.Conn) {
	for {
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		cp, err := packets.ReadPacket(conn)
		if err != nil {
			return
		}
		switch cp.Type {
		case packets.SUBSCRIBE:
			sub := cp.Content.(*packets.Subscribe)
			reasons := make([]byte, len(sub.Subscriptions))
			for i, s := range sub.Subscriptions {
				reasons[i] = s.QoS
			}
			sa := &packets.Suback{
				PacketID:   sub.PacketID,
				Reasons:    reasons,
				Properties: &packets.Properties{},
			}
			_, _ = sa.WriteTo(conn)
		case packets.UNSUBSCRIBE:
			unsub := cp.Content.(*packets.Unsubscribe)
			reasons := make([]byte, len(unsub.Topics))
			ua := &packets.Unsuback{
				PacketID:   unsub.PacketID,
				Reasons:    reasons,
				Properties: &packets.Properties{},
			}
			_, _ = ua.WriteTo(conn)
		case packets.PUBLISH:
			pub := cp.Content.(*packets.Publish)
			if pub.QoS == 1 {
				pa := &packets.Puback{
					PacketID:   pub.PacketID,
					ReasonCode: packets.PubackSuccess,
					Properties: &packets.Properties{},
				}
				_, _ = pa.WriteTo(conn)
			}
			// Echo PUBLISH back to the client with all v5 properties intact (QoS 0).
			echo := &packets.Publish{
				QoS:        0,
				Retain:     pub.Retain,
				Topic:      pub.Topic,
				Properties: pub.Properties,
				Payload:    pub.Payload,
			}
			_, _ = echo.WriteTo(conn)
		case packets.PINGREQ:
			pr := &packets.Pingresp{}
			_, _ = pr.WriteTo(conn)
		case packets.DISCONNECT:
			return
		}
	}
}

func serveV311Session(conn net.Conn) {
	for {
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		firstByte, body, err := readFixedHeaderAndBody(conn)
		if err != nil {
			return
		}
		pktType := firstByte >> 4
		switch pktType {
		case packets.SUBSCRIBE:
			if len(body) < 2 {
				return
			}
			// Return v3.1.1 SUBACK granting QoS 0 for 1 topic.
			_, _ = conn.Write([]byte{0x90, 0x03, body[0], body[1], 0x00})
		case packets.UNSUBSCRIBE:
			if len(body) < 2 {
				return
			}
			_, _ = conn.Write([]byte{0xB0, 0x02, body[0], body[1]})
		case packets.PINGREQ:
			_, _ = conn.Write([]byte{0xD0, 0x00})
		case packets.DISCONNECT:
			return
		}
	}
}

func TestConnect_AutoNegotiatesV5(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV5Accept)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "v5-broker",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolAuto,
	})
	if err != nil {
		t.Fatalf("Connect failed: %v", err)
	}
	if m.Status() != "CONNECTED" {
		t.Errorf("Status = %q, want CONNECTED", m.Status())
	}
	if m.NegotiatedVersion() != models.ProtocolV5 {
		t.Errorf("NegotiatedVersion = %q, want %q", m.NegotiatedVersion(), models.ProtocolV5)
	}
}

func TestConnect_AutoFallbackToV311_LegacyConnack(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV311OnlyLegacyConnack)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "legacy-broker",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolAuto,
	})
	if err != nil {
		t.Fatalf("Connect with fallback failed: %v", err)
	}
	if m.Status() != "CONNECTED" {
		t.Errorf("Status = %q, want CONNECTED", m.Status())
	}
	if m.NegotiatedVersion() != models.ProtocolV311 {
		t.Errorf("NegotiatedVersion = %q, want %q", m.NegotiatedVersion(), models.ProtocolV311)
	}
}

func TestConnect_AutoFallbackToV311_V5UnsupportedCode(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV311OnlyV5Unsupported)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "v5-0x84-broker",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolAuto,
	})
	if err != nil {
		t.Fatalf("Connect with fallback failed: %v", err)
	}
	if m.NegotiatedVersion() != models.ProtocolV311 {
		t.Errorf("NegotiatedVersion = %q, want %q", m.NegotiatedVersion(), models.ProtocolV311)
	}
}

func TestConnect_AutoFallbackToV311_CloseOnV5(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV311OnlyCloseOnV5)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "close-on-v5-broker",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolAuto,
	})
	if err != nil {
		t.Fatalf("Connect with fallback failed: %v", err)
	}
	if m.NegotiatedVersion() != models.ProtocolV311 {
		t.Errorf("NegotiatedVersion = %q, want %q", m.NegotiatedVersion(), models.ProtocolV311)
	}
}

func TestConnect_AutoDoesNotFallbackOnV5AuthError(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV5RejectAuth)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "v5-auth-broker",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolAuto,
	})
	if err == nil {
		t.Fatal("expected auth rejection error, got nil")
	}
	if m.Status() != "ERROR" {
		t.Errorf("Status = %q, want ERROR", m.Status())
	}
	if !strings.Contains(m.ConnectError(), "0x86") || !strings.Contains(m.ConnectError(), "invalid credentials") {
		t.Errorf("ConnectError = %q, want granular v5 reason code 0x86 and reason string", m.ConnectError())
	}
}

func TestConnect_StrictV5FailsOnV311Broker(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV311OnlyLegacyConnack)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "strict-v5",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolV5,
	})
	if err == nil {
		t.Fatal("expected strict v5 connect to fail on v3.1.1-only broker")
	}
	if m.Status() != "ERROR" {
		t.Errorf("Status = %q, want ERROR", m.Status())
	}
	if m.NegotiatedVersion() != "" {
		t.Errorf("NegotiatedVersion = %q, want empty", m.NegotiatedVersion())
	}
}

func TestConnect_ForcedV311(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV311OnlyLegacyConnack)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	err := m.Connect(models.MQTTBroker{
		Name:            "forced-v311",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolV311,
	})
	if err != nil {
		t.Fatalf("Connect v3.1.1 failed: %v", err)
	}
	if m.NegotiatedVersion() != models.ProtocolV311 {
		t.Errorf("NegotiatedVersion = %q, want %q", m.NegotiatedVersion(), models.ProtocolV311)
	}
}

func TestV5_NativePanelAttributionAndPropertiesRoundTrip(t *testing.T) {
	host, port, stop := startMockMQTTBroker(t, modeV5Accept)
	defer stop()

	m := NewManager()
	defer m.Disconnect()

	if err := m.Connect(models.MQTTBroker{
		Name:            "v5-roundtrip",
		Host:            host,
		Port:            port,
		ProtocolVersion: models.ProtocolV5,
	}); err != nil {
		t.Fatalf("Connect failed: %v", err)
	}

	type received struct {
		topic         string
		payload       string
		sourcePanelID string
		props         *models.MessageProperties
	}
	gotCh := make(chan received, 1)

	if err := m.Subscribe("devices/+/telemetry", func(topic string, payload []byte, _ byte, _ bool, sourcePanelID string, props *models.MessageProperties) {
		gotCh <- received{
			topic:         topic,
			payload:       string(payload),
			sourcePanelID: sourcePanelID,
			props:         props,
		}
	}); err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	pf := byte(1)
	ttl := uint32(120)
	wantProps := &models.MessageProperties{
		ContentType:     "application/json",
		PayloadFormat:   &pf,
		MessageExpiry:   &ttl,
		ResponseTopic:   "devices/dev1/ack",
		CorrelationData: "req-42",
		UserProperties: []models.UserProperty{
			{Key: "firmware", Value: "2.4.1"},
			{Key: "trace-id", Value: "abc-999"},
		},
	}

	if err := m.PublishWithProps("devices/dev1/telemetry", 1, false, []byte(`{"temp":22.5}`), "panel-btn-7", wantProps); err != nil {
		t.Fatalf("PublishWithProps failed: %v", err)
	}

	select {
	case got := <-gotCh:
		if got.topic != "devices/dev1/telemetry" {
			t.Errorf("topic = %q, want devices/dev1/telemetry", got.topic)
		}
		if got.payload != `{"temp":22.5}` {
			t.Errorf("payload = %q", got.payload)
		}
		if got.sourcePanelID != "panel-btn-7" {
			t.Errorf("sourcePanelID = %q, want panel-btn-7 (native v5 user property)", got.sourcePanelID)
		}
		if got.props == nil {
			t.Fatal("expected non-nil MessageProperties")
		}
		if got.props.ContentType != "application/json" {
			t.Errorf("ContentType = %q, want application/json", got.props.ContentType)
		}
		if got.props.PayloadFormat == nil || *got.props.PayloadFormat != 1 {
			t.Errorf("PayloadFormat = %v, want 1", got.props.PayloadFormat)
		}
		if got.props.MessageExpiry == nil || *got.props.MessageExpiry != 120 {
			t.Errorf("MessageExpiry = %v, want 120", got.props.MessageExpiry)
		}
		if got.props.ResponseTopic != "devices/dev1/ack" {
			t.Errorf("ResponseTopic = %q, want devices/dev1/ack", got.props.ResponseTopic)
		}
		if got.props.CorrelationData != "req-42" {
			t.Errorf("CorrelationData = %q, want req-42", got.props.CorrelationData)
		}
		if len(got.props.UserProperties) != 2 {
			t.Fatalf("UserProperties len = %d, want 2 (internal panel-id stripped): %+v", len(got.props.UserProperties), got.props.UserProperties)
		}
		if got.props.UserProperties[0].Key != "firmware" || got.props.UserProperties[0].Value != "2.4.1" {
			t.Errorf("UserProperties[0] = %+v", got.props.UserProperties[0])
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for echoed MQTT v5 message")
	}
}

func TestV5_PublishRejectedReasonCode(t *testing.T) {
	mock := &mockV5Client{
		pubResp: &paho5.PublishResponse{
			ReasonCode: packets.PubackNotAuthorized,
			Properties: &paho5.PublishResponseProperties{ReasonString: "ACL denied"},
		},
	}
	m := &MQTTManager{
		status:      "CONNECTED",
		v5Client:    mock,
		v5Connected: true,
		subs:        make(map[string][]MessageHandler),
	}

	err := m.PublishWithProps("restricted/topic", 1, false, []byte("x"), "p1", nil)
	if err == nil {
		t.Fatal("expected error on PUBACK 0x87")
	}
	if !strings.Contains(err.Error(), "0x87") || !strings.Contains(err.Error(), "ACL denied") {
		t.Errorf("err = %q, want granular 0x87 and ACL denied", err.Error())
	}
}

func TestV5_SubscribeRejectedReasonCode(t *testing.T) {
	mock := &mockV5Client{
		subResp: &paho5.Suback{
			Reasons:    []byte{packets.SubackTopicFilterinvalid},
			Properties: &paho5.SubackProperties{ReasonString: "bad filter"},
		},
	}
	m := &MQTTManager{
		status:      "CONNECTED",
		v5Client:    mock,
		v5Connected: true,
		subs:        make(map[string][]MessageHandler),
	}

	err := m.Subscribe("bad/+/filter", func(string, []byte, byte, bool, string, *models.MessageProperties) {})
	if err == nil {
		t.Fatal("expected error on SUBACK 0x8F")
	}
	if !strings.Contains(err.Error(), "0x8F") || !strings.Contains(err.Error(), "bad filter") {
		t.Errorf("err = %q, want granular 0x8F and bad filter", err.Error())
	}
}

func TestV5_BinaryCorrelationDataAndFallbackClassifier(t *testing.T) {
	rawBin := []byte{0xFF, 0xFE, 0x00, 0x01}
	_, props := fromPahoV5Properties(&paho5.PublishProperties{
		CorrelationData: rawBin,
	})
	if props == nil || !strings.HasPrefix(props.CorrelationData, "base64:") {
		t.Fatalf("expected base64-encoded binary correlation data, got %+v", props)
	}
	back := toPahoV5Properties("", props)
	if !bytes.Equal(back.CorrelationData, rawBin) {
		t.Errorf("round-tripped binary correlation data = %x, want %x", back.CorrelationData, rawBin)
	}

	if !shouldFallbackToV311(io.EOF) {
		t.Error("expected fallback on io.EOF")
	}
	if !shouldFallbackToV311(autopaho.NewConnackError(errors.New("denied"), &paho5.Connack{ReasonCode: packets.ConnackUnsupportedProtocolVersion})) {
		t.Error("expected fallback on CONNACK 0x84")
	}
	if shouldFallbackToV311(autopaho.NewConnackError(errors.New("denied"), &paho5.Connack{ReasonCode: packets.ConnackNotAuthorized})) {
		t.Error("should not fall back on CONNACK 0x87 (Not Authorized)")
	}
	if shouldFallbackToV311(context.DeadlineExceeded) {
		t.Error("should not fall back on context.DeadlineExceeded")
	}
}

func TestV5_ReasonFormatters(t *testing.T) {
	if s := formatDisconnectReason(packets.DisconnectSessionTakenOver, "new client"); !strings.Contains(s, "0x8E") || !strings.Contains(s, "new client") {
		t.Errorf("formatDisconnectReason = %q", s)
	}
	if s := formatConnackReason(packets.ConnackQuotaExceeded, ""); !strings.Contains(s, "0x97") {
		t.Errorf("formatConnackReason = %q", s)
	}
	for _, code := range []byte{
		packets.PubackSuccess,
		packets.PubackNoMatchingSubscribers,
		packets.PubackUnspecifiedError,
		packets.PubackImplementationSpecificError,
		packets.PubackNotAuthorized,
		packets.PubackTopicNameInvalid,
		packets.PubackPacketIdentifierInUse,
		packets.PubackQuotaExceeded,
		packets.PubackPayloadFormatInvalid,
		0xFE,
	} {
		if s := formatPubackReason(code, ""); s == "" {
			t.Errorf("empty formatPubackReason for 0x%02X", code)
		}
	}
	for _, code := range []byte{
		packets.SubackGrantedQoS0,
		packets.SubackGrantedQoS1,
		packets.SubackGrantedQoS2,
		packets.SubackUnspecifiederror,
		packets.SubackImplementationspecificerror,
		packets.SubackNotauthorized,
		packets.SubackTopicFilterinvalid,
		packets.SubackPacketIdentifierinuse,
		packets.SubackQuotaexceeded,
		packets.SubackSharedSubscriptionnotsupported,
		packets.SubackSubscriptionIdentifiersnotsupported,
		packets.SubackWildcardsubscriptionsnotsupported,
		0xFE,
	} {
		if s := formatSubackReason(code, ""); s == "" {
			t.Errorf("empty formatSubackReason for 0x%02X", code)
		}
	}
}

func TestV5_HandleV5Message_SysAndWildcard(t *testing.T) {
	m := NewManager()
	var hashHits, sysHashHits, sysExactHits int
	m.subs["#"] = []MessageHandler{func(string, []byte, byte, bool, string, *models.MessageProperties) { hashHits++ }}
	m.subs["$SYS/#"] = []MessageHandler{func(string, []byte, byte, bool, string, *models.MessageProperties) { sysHashHits++ }}
	m.subs["$SYS/broker/version"] = []MessageHandler{func(string, []byte, byte, bool, string, *models.MessageProperties) { sysExactHits++ }}

	m.handleV5Message(&paho5.Publish{Topic: "$SYS/broker/version", Payload: []byte("mosquitto 2.0")})
	if hashHits != 0 {
		t.Errorf("'#' must not receive $SYS topics, got %d hits", hashHits)
	}
	if sysHashHits != 1 || sysExactHits != 1 {
		t.Errorf("expected sysHashHits=1 sysExactHits=1, got %d / %d", sysHashHits, sysExactHits)
	}
}

func TestRegistry_V5NegotiatedVersionAndHistoryProps(t *testing.T) {
	r := NewRegistry(nil)
	if got := r.NegotiatedVersion("missing"); got != "" {
		t.Errorf("NegotiatedVersion(missing) = %q, want empty", got)
	}
	mgr := NewManager()
	mgr.negotiatedVersion = models.ProtocolV5
	r.mu.Lock()
	r.clients["b1"] = mgr
	r.mu.Unlock()
	if got := r.NegotiatedVersion("b1"); got != models.ProtocolV5 {
		t.Errorf("NegotiatedVersion(b1) = %q, want %q", got, models.ProtocolV5)
	}
}
