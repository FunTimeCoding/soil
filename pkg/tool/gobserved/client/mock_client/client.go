package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

type Client struct {
	Failure        error
	Dashboards     []client.Dashboard
	Alerts         client.AlertResult
	Silences       client.SilenceResult
	Rules          client.RuleResult
	Exported       client.Export
	Logs           map[string]client.LogResult
	LogMetric      client.LogMetricResult
	History        []client.HistoryRecord
	Tops           []client.HistoryTop
	HistoryStatus  client.HistoryStatus
	HistoryNamed   []string
	TopAsked       []client.GetHistoryTopParams
	Posted         []client.SilenceRequest
	AlertsAsked    []client.GetAlertsParams
	RulesAsked     []client.GetRulesParams
	LogsAsked      []client.GetLogsParams
	LogMetricAsked []client.GetLogMetricParams
	Asked          []string
	Instances      []string
	Closed         int
}
