package mock_client

import "github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"

type Client struct {
	Failure     error
	Dashboards  []client.Dashboard
	Alerts      client.AlertResult
	Silences    client.SilenceResult
	Rules       client.RuleResult
	Exported    client.Export
	Posted      []client.SilenceRequest
	AlertsAsked []client.GetAlertsParams
	RulesAsked  []client.GetRulesParams
	Asked       []string
	Instances   []string
	Closed      int
}
