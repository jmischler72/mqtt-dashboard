package ws_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	mqttclient "mqtt-dashboard/mqtt"
	wspackage "mqtt-dashboard/ws"

	"github.com/gorilla/websocket"
)

// externalMockBrokerSub implements wspackage.BrokerSubscriber for external tests.
type externalMockBrokerSub struct {
	mu           sync.Mutex
	defaultID    string
	handlers     map[string]mqttclient.MessageHandler
	unsubscribed []string
}

func (m *externalMockBrokerSub) Subscribe(brokerID, topic string, handler mqttclient.MessageHandler) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.handlers == nil {
		m.handlers = make(map[string]mqttclient.MessageHandler)
	}
	m.handlers[brokerID+":"+topic] = handler
	return nil
}

func (m *externalMockBrokerSub) Unsubscribe(brokerID, topic string, handler mqttclient.MessageHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := brokerID + ":" + topic
	delete(m.handlers, key)
	m.unsubscribed = append(m.unsubscribed, key)
}

func (m *externalMockBrokerSub) emit(brokerID, topic, payload string) {
	m.mu.Lock()
	h := m.handlers[brokerID+":"+topic]
	m.mu.Unlock()
	if h != nil {
		h(topic, []byte(payload), 1, false, "", nil)
	}
}

func (m *externalMockBrokerSub) DefaultBrokerID() string {
	return m.defaultID
}

func (m *externalMockBrokerSub) IsRetained(brokerID, topic string) bool {
	return false
}

func (m *externalMockBrokerSub) GetRetainedPanel(brokerID, topic string) string {
	return ""
}

func dialWS(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial: %v", err)
	}
	return conn
}

func TestServeWS_Upgrade(t *testing.T) {
	reg := &externalMockBrokerSub{}
	hub := wspackage.NewHub(reg)

	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	conn := dialWS(t, srv)
	defer conn.Close()

	// Give the server a moment to register the client
	time.Sleep(20 * time.Millisecond)
}

func TestServeWS_SendSubscribeRequest(t *testing.T) {
	reg := &externalMockBrokerSub{defaultID: "broker1"}
	hub := wspackage.NewHub(reg)

	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	conn := dialWS(t, srv)
	defer conn.Close()

	subReq := wspackage.SubscribeRequest{
		PanelID:  "panel1",
		BrokerID: "broker1",
		Topics:   []string{"sensor/temp"},
	}
	msg, err := json.Marshal(subReq)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
		t.Fatalf("write: %v", err)
	}

	// Allow server goroutine to process the subscription
	time.Sleep(50 * time.Millisecond)
}

func TestServeWS_ClientDisconnectCloses(t *testing.T) {
	reg := &externalMockBrokerSub{}
	hub := wspackage.NewHub(reg)

	srv := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer srv.Close()

	conn := dialWS(t, srv)
	// Close immediately — server should handle gracefully
	conn.Close()

	// Give server goroutine a moment to clean up
	time.Sleep(50 * time.Millisecond)
}

type mockFrameConn struct {
	in     chan []byte
	out    chan []byte
	closed chan struct{}
	once   sync.Once
}

func newMockFrameConn() *mockFrameConn {
	return &mockFrameConn{
		in:     make(chan []byte, 8),
		out:    make(chan []byte, 8),
		closed: make(chan struct{}),
	}
}

func (m *mockFrameConn) ReadFrame() ([]byte, error) {
	select {
	case b, ok := <-m.in:
		if !ok {
			return nil, io.EOF
		}
		return b, nil
	case <-m.closed:
		return nil, io.EOF
	}
}

func (m *mockFrameConn) WriteFrame(data []byte) error {
	select {
	case <-m.closed:
		return io.EOF
	case m.out <- data:
		return nil
	}
}

func (m *mockFrameConn) Close() error {
	m.once.Do(func() { close(m.closed) })
	return nil
}

func TestServeFrames_SubscribeDeliverUnsubscribeAndClose(t *testing.T) {
	reg := &externalMockBrokerSub{defaultID: "default-broker"}
	hub := wspackage.NewHub(reg)
	conn := newMockFrameConn()

	done := make(chan struct{})
	go func() {
		hub.ServeFrames(conn)
		close(done)
	}()

	// Subscribe using default broker fallback (empty broker_id)
	subBytes, _ := json.Marshal(wspackage.SubscribeRequest{
		PanelID: "p1",
		Topics:  []string{"home/temp"},
	})
	conn.in <- subBytes

	// Wait until handler is registered
	deadline := time.Now().Add(time.Second)
	for {
		reg.mu.Lock()
		_, ok := reg.handlers["default-broker:home/temp"]
		reg.mu.Unlock()
		if ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("timed out waiting for hub subscription")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// Emit a broker message and expect a JSON frame on conn.out
	reg.emit("default-broker", "home/temp", "21.5")

	select {
	case raw := <-conn.out:
		var msg wspackage.WSMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal frame: %v", err)
		}
		if msg.Topic != "home/temp" || msg.Payload != "21.5" || msg.PanelID != "p1" {
			t.Fatalf("unexpected ws message: %+v", msg)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for outgoing frame")
	}

	// Unsubscribe panel
	unsubBytes, _ := json.Marshal(wspackage.SubscribeRequest{
		Action:  "unsubscribe",
		PanelID: "p1",
	})
	conn.in <- unsubBytes

	// Close input stream and ensure ServeFrames exits cleanly
	close(conn.in)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ServeFrames to exit")
	}

	reg.mu.Lock()
	unsubCount := len(reg.unsubscribed)
	reg.mu.Unlock()
	if unsubCount == 0 {
		t.Fatal("expected topic to be unsubscribed on disconnect")
	}
}
