package constant

import "time"

const (
	MetricsPath           = "/metrics"
	MetricsTitle          = "Metrics"
	OverviewTitle         = "Alerts"
	ActiveAlertsEvent     = "active-alerts"
	SuppressedAlertsEvent = "suppressed-alerts"
	PendingAlertsEvent    = "pending-alerts"
	SummaryEvent          = "summary"
	NothingFiring         = "Nothing firing."
	FirstReadPending      = "Waiting for the first read of Alertmanager."
	RunbookLabel          = "runbook"
	Silenced              = "silenced"
	Inhibited             = "inhibited"
	AlertPollInterval     = 30 * time.Second
	LogDefaultSpan        = time.Hour
)

var IdentifyingLabels = []string{
	"instance",
	"namespace",
	"job",
	"node",
	"pod",
	"service",
}
