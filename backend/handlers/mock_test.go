package handlers_test

import (
	"errors"
	"fmt"
	"sync"

	"mqtt-dashboard/cron"
	"mqtt-dashboard/logic"
	"mqtt-dashboard/models"
)

// errTest is a sentinel error used in tests.
var errTest = errors.New("test error")

// mockRegistry implements handlers.BrokerRegistry.
type mockRegistry struct {
	mu                 sync.Mutex
	statuses           map[string]string
	negotiatedVersions map[string]string
	defaultID          string
	publishErr         error
	addBrokerErr       error
	publishCalls       []publishCall
}

type publishCall struct {
	brokerID string
	topic    string
	payload  []byte
	qos      byte
	retain   bool
	panelID  string
	props    *models.MessageProperties
}

func newMockRegistry() *mockRegistry {
	return &mockRegistry{
		statuses:           make(map[string]string),
		negotiatedVersions: make(map[string]string),
	}
}

func (m *mockRegistry) AddBroker(broker models.MQTTBroker) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.addBrokerErr != nil {
		m.statuses[broker.ID] = "ERROR"
		return m.addBrokerErr
	}
	m.statuses[broker.ID] = "CONNECTED"
	if broker.ProtocolVersion == models.ProtocolV311 {
		m.negotiatedVersions[broker.ID] = models.ProtocolV311
	} else {
		m.negotiatedVersions[broker.ID] = models.ProtocolV5
	}
	return nil
}

func (m *mockRegistry) RemoveBroker(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.statuses, id)
	delete(m.negotiatedVersions, id)
	if m.defaultID == id {
		m.defaultID = ""
	}
}

func (m *mockRegistry) SetDefault(id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.defaultID = id
}

func (m *mockRegistry) DefaultBrokerID() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.defaultID
}

func (m *mockRegistry) Status(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.statuses[id]; ok {
		return s
	}
	return "DISCONNECTED"
}

func (m *mockRegistry) StatusError(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.statuses[id]; ok && s == "ERROR" && m.addBrokerErr != nil {
		return m.addBrokerErr.Error()
	}
	return ""
}

func (m *mockRegistry) NegotiatedVersion(id string) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.negotiatedVersions[id]
}

func (m *mockRegistry) Publish(brokerID, topic string, qos byte, retain bool, payload []byte, panelID ...string) error {
	var pid string
	if len(panelID) > 0 {
		pid = panelID[0]
	}
	return m.PublishWithProps(brokerID, topic, qos, retain, payload, pid, nil)
}

func (m *mockRegistry) PublishWithProps(brokerID, topic string, qos byte, retain bool, payload []byte, panelID string, props *models.MessageProperties) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.publishCalls = append(m.publishCalls, publishCall{brokerID, topic, payload, qos, retain, panelID, props})
	return m.publishErr
}

func (m *mockRegistry) GetStats(brokerID string) *models.BrokerStats {
	return &models.BrokerStats{
		Version:          "test-version",
		Uptime:           3600,
		ClientsConnected: 1,
	}
}

// mockScheduler implements handlers.CronScheduler.
type mockScheduler struct {
	mu        sync.Mutex
	jobs      map[string]*cron.JobInfo
	addErr    error
	toggleErr error
	addCalls  int
}

func newMockScheduler() *mockScheduler {
	return &mockScheduler{jobs: make(map[string]*cron.JobInfo)}
}

func (m *mockScheduler) AddJob(panelID, brokerID, cronExpr, topic, payload string, qos byte, retain bool, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addCalls++
	if m.addErr != nil {
		return m.addErr
	}
	m.jobs[panelID] = &cron.JobInfo{
		PanelID:  panelID,
		BrokerID: brokerID,
		CronExpr: cronExpr,
		Topic:    topic,
		Payload:  payload,
		QoS:      qos,
		Retain:   retain,
		Enabled:  enabled,
	}
	return nil
}

func (m *mockScheduler) RemoveJob(panelID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.jobs, panelID)
}

func (m *mockScheduler) ToggleJob(panelID string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.toggleErr != nil {
		return m.toggleErr
	}
	if info, ok := m.jobs[panelID]; ok {
		info.Enabled = enabled
		return nil
	}
	return fmt.Errorf("job %q not found", panelID)
}

func (m *mockScheduler) GetJob(panelID string) (*cron.JobInfo, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	info, ok := m.jobs[panelID]
	return info, ok
}

func (m *mockScheduler) GetJobs() []*cron.JobInfo {
	m.mu.Lock()
	defer m.mu.Unlock()
	res := make([]*cron.JobInfo, 0, len(m.jobs))
	for _, j := range m.jobs {
		cp := *j
		res = append(res, &cp)
	}
	return res
}

type mockInvalidator struct {
	invalidated []string
}

func (m *mockInvalidator) InvalidatePanelMeta(panelID string) {
	m.invalidated = append(m.invalidated, panelID)
}

// mockLogicEngine implements handlers.LogicEngine.
type mockLogicEngine struct {
	mu          sync.Mutex
	rules       map[string]*logic.Rule
	statuses    map[string]*logic.RuleStatus
	addErr      error
	toggleErr   error
	removeCalls []string
	addCalls    int
}

func newMockLogicEngine() *mockLogicEngine {
	return &mockLogicEngine{
		rules:    make(map[string]*logic.Rule),
		statuses: make(map[string]*logic.RuleStatus),
	}
}

func (m *mockLogicEngine) AddRule(rule *logic.Rule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.addCalls++
	if m.addErr != nil {
		return m.addErr
	}
	cp := *rule
	m.rules[rule.PanelID] = &cp
	m.statuses[rule.PanelID] = &logic.RuleStatus{
		PanelID:      rule.PanelID,
		Enabled:      rule.Enabled,
		CurrentState: "idle",
	}
	return nil
}

func (m *mockLogicEngine) RemoveRule(panelID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.removeCalls = append(m.removeCalls, panelID)
	delete(m.rules, panelID)
	delete(m.statuses, panelID)
}

func (m *mockLogicEngine) ToggleRule(panelID string, enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.toggleErr != nil {
		return m.toggleErr
	}
	rule, ok := m.rules[panelID]
	if !ok {
		return fmt.Errorf("rule %q not found", panelID)
	}
	rule.Enabled = enabled
	if st, ok2 := m.statuses[panelID]; ok2 {
		st.Enabled = enabled
	}
	return nil
}

func (m *mockLogicEngine) GetRule(panelID string) (*logic.Rule, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rule, ok := m.rules[panelID]
	if !ok {
		return nil, false
	}
	cp := *rule
	return &cp, true
}

func (m *mockLogicEngine) GetStatus(panelID string) (*logic.RuleStatus, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.statuses[panelID]
	if !ok {
		return nil, false
	}
	cp := *st
	return &cp, true
}

func (m *mockLogicEngine) PrimeCache(brokerID, topic, payload string) {
}

