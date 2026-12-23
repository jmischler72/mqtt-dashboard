package ws

import (
	"encoding/json"
	"sync"
	"testing"

	"mqtt-dashboard/db"
	"mqtt-dashboard/models"
	mqttclient "mqtt-dashboard/mqtt"

	"github.com/google/uuid"
)

func TestMarshalMessage_EncodesJSON(t *testing.T) {
	raw := marshalMessage(WSMessage{
		PanelID:  "panel-1",
		BrokerID: "b1",
		Topic:    "sensor/temp",
		Payload:  "42",
	})

	var got WSMessage
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("unmarshal marshaled message: %v", err)
	}
	if got.PanelID != "panel-1" || got.BrokerID != "b1" || got.Topic != "sensor/temp" || got.Payload != "42" {
		t.Fatalf("unexpected marshaled payload: %+v", got)
	}
	if got.Timestamp != "" {
		t.Fatalf("expected empty timestamp when not set, got %q", got.Timestamp)
	}
}

// mockBrokerSub implements BrokerSubscriber for hub tests.
type mockBrokerSub struct {
	mu           sync.Mutex
	subscribed   map[string]mqttclient.MessageHandler
	unsubscribed []string
	defaultID    string
	subscribeErr   error
	retained       map[string]bool   // "broker:topic" → retained
	retainedPanels map[string]string // "broker:topic" → panelID
}

func newMockBrokerSub() *mockBrokerSub {
	return &mockBrokerSub{
		subscribed:     make(map[string]mqttclient.MessageHandler),
		retained:       make(map[string]bool),
		retainedPanels: make(map[string]string),
	}
}

func (m *mockBrokerSub) IsRetained(brokerID, topic string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.retained[brokerID+":"+topic]
}

func (m *mockBrokerSub) GetRetainedPanel(brokerID, topic string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.retainedPanels[brokerID+":"+topic]
}

func (m *mockBrokerSub) Subscribe(brokerID, topic string, handler mqttclient.MessageHandler) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.subscribed[brokerID+":"+topic] = handler
	return m.subscribeErr
}

func (m *mockBrokerSub) Unsubscribe(brokerID, topic string, _ mqttclient.MessageHandler) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := brokerID + ":" + topic
	delete(m.subscribed, key)
	m.unsubscribed = append(m.unsubscribed, key)
}

func (m *mockBrokerSub) DefaultBrokerID() string {
	return m.defaultID
}

func (m *mockBrokerSub) trigger(brokerID, topic string, payload []byte, sourcePanelID ...string) {
	m.mu.Lock()
	h, ok := m.subscribed[brokerID+":"+topic]
	m.mu.Unlock()
	if ok {
		var src string
		if len(sourcePanelID) > 0 {
			src = sourcePanelID[0]
		}
		h(topic, payload, 0, false, src, nil)
	}
}

func (m *mockBrokerSub) triggerWithProps(brokerID, topic string, payload []byte, sourcePanelID string, props *models.MessageProperties) {
	m.mu.Lock()
	h, ok := m.subscribed[brokerID+":"+topic]
	m.mu.Unlock()
	if ok {
		h(topic, payload, 0, false, sourcePanelID, props)
	}
}

func newTestClient(hub *Hub) *Client {
	return &Client{
		id:   uuid.New().String(),
		hub:  hub,
		send: make(chan WSMessage, 16),
	}
}

func TestRegister_AddsClient(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)

	hub.mu.RLock()
	_, ok := hub.clients[c.id]
	hub.mu.RUnlock()

	if !ok {
		t.Error("client should be in hub.clients after Register")
	}
}

func TestUnregister_RemovesClient(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Unregister(c)

	hub.mu.RLock()
	_, ok := hub.clients[c.id]
	hub.mu.RUnlock()

	if ok {
		t.Error("client should not be in hub.clients after Unregister")
	}
}

func TestSubscribe_CallsRegistrySubscribe(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"test/topic"})

	reg.mu.Lock()
	_, ok := reg.subscribed["broker1:test/topic"]
	reg.mu.Unlock()

	if !ok {
		t.Error("expected registry.Subscribe to be called with broker1:test/topic")
	}
}

func TestSubscribe_FanOutMessage(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	c.panelID = "panel1"
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"sensor/temp"})

	// Trigger message via mock registry
	reg.trigger("broker1", "sensor/temp", []byte("42"))

	select {
	case msg := <-c.send:
		if msg.Topic != "sensor/temp" {
			t.Errorf("msg.Topic = %q, want 'sensor/temp'", msg.Topic)
		}
		if msg.Payload != "42" {
			t.Errorf("msg.Payload = %q, want '42'", msg.Payload)
		}
		if msg.BrokerID != "broker1" {
			t.Errorf("msg.BrokerID = %q, want 'broker1'", msg.BrokerID)
		}
		if msg.Timestamp == "" {
			t.Errorf("msg.Timestamp should be set")
		}
	default:
		t.Fatal("expected message in client send channel")
	}
}

func TestSubscribe_StampsRetainedFromRegistry(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"sensor/temp"})

	// The broker delivers live messages with retained=false even for topics that
	// hold a retained value; the hub must stamp retained from the registry set.
	reg.mu.Lock()
	reg.retained["broker1:sensor/temp"] = true
	reg.mu.Unlock()

	reg.trigger("broker1", "sensor/temp", []byte("42"))

	select {
	case msg := <-c.send:
		if !msg.Retained {
			t.Error("msg.Retained = false, want true (stamped from registry)")
		}
	default:
		t.Fatal("expected message in client send channel")
	}
}

func TestUnregister_UnsubscribesFromBroker(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"my/topic"})
	hub.Unregister(c)

	reg.mu.Lock()
	unsubbed := make([]string, len(reg.unsubscribed))
	copy(unsubbed, reg.unsubscribed)
	reg.mu.Unlock()

	found := false
	for _, key := range unsubbed {
		if key == "broker1:my/topic" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected Unsubscribe called for broker1:my/topic, got %v", unsubbed)
	}
}

func TestSubscribe_SingleMQTTSubscriptionPerTopic(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c1 := newTestClient(hub)
	c2 := newTestClient(hub)
	hub.Register(c1)
	hub.Register(c2)

	hub.Subscribe(c1, "b1", []string{"shared/topic"})
	hub.Subscribe(c2, "b1", []string{"shared/topic"})

	// registry Subscribe should only be called once for the same broker+topic
	reg.mu.Lock()
	n := len(reg.subscribed)
	reg.mu.Unlock()

	if n != 1 {
		t.Errorf("expected 1 MQTT subscription for shared topic, got %d", n)
	}
}

func TestBuildMQTTHandler_DropOnFullChannel(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	// Create client with a channel that's already full
	c := &Client{
		id:      uuid.New().String(),
		panelID: "panel1",
		hub:     hub,
		send:    make(chan WSMessage), // no buffer (unbuffered)
	}
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"t"})

	// This should not block (drop on full)
	done := make(chan struct{})
	go func() {
		reg.trigger("broker1", "t", []byte("data"))
		close(done)
	}()

	select {
	case <-done:
		// success — did not block
	case <-make(chan struct{}):
		t.Fatal("trigger blocked unexpectedly")
	}
}

func TestSubscribe_PropagatesSourcePanelID(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"sensor/temp"})

	reg.trigger("broker1", "sensor/temp", []byte("42"), "panel-xyz")

	select {
	case msg := <-c.send:
		if msg.SourcePanelID != "panel-xyz" {
			t.Errorf("msg.SourcePanelID = %q, want 'panel-xyz'", msg.SourcePanelID)
		}
	default:
		t.Fatal("expected message in client send channel")
	}
}

func TestSubscribe_RetainedReplayRecoversSourcePanelID(t *testing.T) {
	reg := newMockBrokerSub()
	reg.retained["broker1:sensor/temp"] = true
	reg.retainedPanels["broker1:sensor/temp"] = "panel-retained-1"
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "broker1", []string{"sensor/temp"})

	// Replayed retained message arrives with sourcePanelID == ""
	reg.trigger("broker1", "sensor/temp", []byte("42"), "")

	select {
	case msg := <-c.send:
		if !msg.Retained {
			t.Errorf("expected msg.Retained = true")
		}
		if msg.SourcePanelID != "panel-retained-1" {
			t.Errorf("msg.SourcePanelID = %q, want 'panel-retained-1'", msg.SourcePanelID)
		}
	default:
		t.Fatal("expected message in client send channel")
	}
}

func TestResolvePanelMeta_NegativeCaching(t *testing.T) {
	hub := NewHub(newMockBrokerSub())
	// No db configured, so non-existent panel returns empty
	title, dashID := hub.resolvePanelMeta("nonexistent")
	if title != "" || dashID != "" {
		t.Errorf("expected empty meta for nonexistent panel, got title=%q dashID=%q", title, dashID)
	}

	// Invalidate works cleanly even on un-cached or negative-cached
	hub.InvalidatePanelMeta("nonexistent")
}

func TestClient_ConcurrentSendAndClose(t *testing.T) {
	c := &Client{
		id:   "test-concurrent",
		send: make(chan WSMessage, 10),
	}

	var wg sync.WaitGroup
	// Goroutine sending messages
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.Send(WSMessage{Topic: "test", Payload: "hello"})
			}
		}()
	}

	// Goroutine closing client
	wg.Add(1)
	go func() {
		defer wg.Done()
		c.Close()
	}()

	wg.Wait()
	// Must not panic and Send must return false after Close
	if c.Send(WSMessage{Topic: "test"}) {
		t.Error("Send on closed client returned true, want false")
	}
}

func TestHub_UnregisterConcurrentSend(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "b1", []string{"sensor/temp"})

	var wg sync.WaitGroup
	// Trigger messages from MQTT handler
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 500; j++ {
				reg.trigger("b1", "sensor/temp", []byte("42"))
			}
		}()
	}

	// Concurrently unregister client
	wg.Add(1)
	go func() {
		defer wg.Done()
		hub.Unregister(c)
	}()

	wg.Wait()
}

func TestHub_MultiplexedPanels(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c := newTestClient(hub)
	hub.Register(c)

	// Panel 1 subscribes to broker1 topicA
	hub.SubscribePanel(c, "panel1", "b1", []string{"sensor/topicA"})
	// Panel 2 subscribes to broker2 topicB on the SAME connection
	hub.SubscribePanel(c, "panel2", "b2", []string{"sensor/topicB"})

	// Verify both MQTT subscriptions are active
	if _, ok := reg.subscribed["b1:sensor/topicA"]; !ok {
		t.Fatal("expected b1:sensor/topicA subscribed")
	}
	if _, ok := reg.subscribed["b2:sensor/topicB"]; !ok {
		t.Fatal("expected b2:sensor/topicB subscribed")
	}

	// Trigger message on topicA
	reg.trigger("b1", "sensor/topicA", []byte("msgA"))
	select {
	case msg := <-c.send:
		if msg.Topic != "sensor/topicA" || msg.Payload != "msgA" {
			t.Fatalf("unexpected message: %+v", msg)
		}
	default:
		t.Fatal("expected msgA on client send")
	}

	// Trigger message on topicB
	reg.trigger("b2", "sensor/topicB", []byte("msgB"))
	select {
	case msg := <-c.send:
		if msg.Topic != "sensor/topicB" || msg.Payload != "msgB" {
			t.Fatalf("unexpected message: %+v", msg)
		}
	default:
		t.Fatal("expected msgB on client send")
	}

	// Unsubscribe panel1 only
	hub.UnsubscribePanel(c, "panel1")

	// topicA should be unsubscribed from broker
	if _, ok := reg.subscribed["b1:sensor/topicA"]; ok {
		t.Error("b1:sensor/topicA should be unsubscribed")
	}
	// topicB should still be subscribed
	if _, ok := reg.subscribed["b2:sensor/topicB"]; !ok {
		t.Error("b2:sensor/topicB should still be subscribed")
	}

	// Unregister client cleans up topicB
	hub.Unregister(c)
	if _, ok := reg.subscribed["b2:sensor/topicB"]; ok {
		t.Error("b2:sensor/topicB should be unsubscribed after unregister")
	}
}

func TestHub_CloseAllClients(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)

	c1 := &Client{id: "c1", send: make(chan WSMessage, 10)}
	c2 := &Client{id: "c2", send: make(chan WSMessage, 10)}
	hub.Register(c1)
	hub.Register(c2)

	hub.SubscribePanel(c1, "p1", "b1", []string{"topic1"})
	hub.SubscribePanel(c2, "p2", "b2", []string{"topic2"})

	hub.CloseAllClients()

	hub.mu.RLock()
	clientCount := len(hub.clients)
	hub.mu.RUnlock()
	if clientCount != 0 {
		t.Errorf("expected 0 clients after CloseAllClients, got %d", clientCount)
	}

	if !c1.closed || !c2.closed {
		t.Errorf("expected clients to be marked closed")
	}
}

func TestHub_ClearPanelMetaCache(t *testing.T) {
	hub := NewHub(newMockBrokerSub())
	hub.panelMetaCache.Store("p1", panelMeta{title: "Panel 1", dashboardID: "d1", found: true})
	hub.panelMetaCache.Store("p2", panelMeta{title: "Panel 2", dashboardID: "d2", found: true})

	hub.ClearPanelMetaCache()

	count := 0
	hub.panelMetaCache.Range(func(key, value any) bool {
		count++
		return true
	})
	if count != 0 {
		t.Errorf("expected empty panelMetaCache, got %d entries", count)
	}
}

func TestHub_ResolvePanelMeta(t *testing.T) {
	// 1. Without DB
	hubNoDB := NewHub(newMockBrokerSub())
	title, dash := hubNoDB.resolvePanelMeta("p1")
	if title != "" || dash != "" {
		t.Errorf("expected empty meta without DB, got %q, %q", title, dash)
	}

	// 2. With DB
	database, err := db.InitDB(":memory:")
	if err != nil {
		t.Fatalf("InitDB: %v", err)
	}
	defer database.Close()
	database.Exec(`INSERT INTO dashboards (id, name) VALUES ('d1', 'Test Dash')`)
	database.Exec(`INSERT INTO dashboard_layouts (id, dashboard_id, title, panel_type, x, y, w, h) VALUES ('p-exists', 'd1', 'My Panel', 'button', 0, 0, 1, 1)`)

	hub := NewHub(newMockBrokerSub(), database)

	// Panel not found (first call queries DB, second call hits cache)
	t1, d1 := hub.resolvePanelMeta("p-not-found")
	if t1 != "" || d1 != "" {
		t.Errorf("expected empty for not found")
	}
	t2, d2 := hub.resolvePanelMeta("p-not-found")
	if t2 != "" || d2 != "" {
		t.Errorf("expected empty for cached not found")
	}

	// Panel exists (first call queries DB, second call hits cache)
	t3, d3 := hub.resolvePanelMeta("p-exists")
	if t3 != "My Panel" || d3 != "d1" {
		t.Errorf("expected 'My Panel' and 'd1', got %q, %q", t3, d3)
	}
	t4, d4 := hub.resolvePanelMeta("p-exists")
	if t4 != "My Panel" || d4 != "d1" {
		t.Errorf("expected cached 'My Panel' and 'd1', got %q, %q", t4, d4)
	}

	hub.InvalidatePanelMeta("p-exists")
	hub.ClearPanelMetaCache()

	c := newTestClient(hub)
	hub.Register(c)
	c.SetPanelID("p-exists")
	c.Send(WSMessage{Topic: "test"})
	c.Close()
}

func TestHub_ForwardsMQTTv5Properties(t *testing.T) {
	reg := newMockBrokerSub()
	hub := NewHub(reg)
	c := newTestClient(hub)
	hub.Register(c)
	hub.Subscribe(c, "b1", []string{"sensors/v5"})

	ttl := uint32(45)
	props := &models.MessageProperties{
		ContentType:   "application/json",
		MessageExpiry: &ttl,
		UserProperties: []models.UserProperty{
			{Key: "fw", Value: "3.0"},
		},
	}
	reg.triggerWithProps("b1", "sensors/v5", []byte(`{"ok":true}`), "", props)

	msg := <-c.send
	if msg.Properties == nil {
		t.Fatal("expected WSMessage.Properties to be populated")
	}
	if msg.Properties.ContentType != "application/json" {
		t.Errorf("ContentType = %q, want application/json", msg.Properties.ContentType)
	}
	if msg.Properties.MessageExpiry == nil || *msg.Properties.MessageExpiry != 45 {
		t.Errorf("MessageExpiry = %v, want 45", msg.Properties.MessageExpiry)
	}
	if len(msg.Properties.UserProperties) != 1 || msg.Properties.UserProperties[0].Key != "fw" {
		t.Errorf("UserProperties = %+v", msg.Properties.UserProperties)
	}
}



