package handlers

import (
	"mqtt-dashboard/cron"
	"mqtt-dashboard/logic"
	"mqtt-dashboard/models"
)

// BrokerRegistry is the interface for managing MQTT broker connections.
type BrokerRegistry interface {
	AddBroker(broker models.MQTTBroker) error
	RemoveBroker(id string)
	SetDefault(id string)
	DefaultBrokerID() string
	Status(id string) string
	StatusError(id string) string
	NegotiatedVersion(id string) string
	Publish(brokerID, topic string, qos byte, retain bool, payload []byte, panelID ...string) error
	PublishWithProps(brokerID, topic string, qos byte, retain bool, payload []byte, panelID string, props *models.MessageProperties) error
	GetStats(brokerID string) *models.BrokerStats
}

// CronScheduler is the interface for managing scheduled publish jobs.
type CronScheduler interface {
	AddJob(panelID, brokerID, cronExpr, topic, payload string, qos byte, retain bool, enabled bool) error
	RemoveJob(panelID string)
	ToggleJob(panelID string, enabled bool) error
	GetJob(panelID string) (*cron.JobInfo, bool)
	GetJobs() []*cron.JobInfo
}

// LogicEngine is the interface for managing event-driven logic rules.
type LogicEngine interface {
	AddRule(rule *logic.Rule) error
	RemoveRule(panelID string)
	ToggleRule(panelID string, enabled bool) error
	GetRule(panelID string) (*logic.Rule, bool)
	GetStatus(panelID string) (*logic.RuleStatus, bool)
	PrimeCache(brokerID, topic, payload string)
}

// PanelMetaInvalidator invalidates cached metadata for a panel.
type PanelMetaInvalidator interface {
	InvalidatePanelMeta(panelID string)
}
