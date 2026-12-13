package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/client"
)

type Client interface {
	GetDashboards(
		x context.Context,
		instance string,
	) ([]client.Dashboard, error)
	GetDashboard(
		x context.Context,
		instance string,
		identifier string,
	) (*client.DashboardDetail, error)
	GetDashboardQueries(
		x context.Context,
		instance string,
		identifier string,
	) ([]client.PanelQuery, error)
	GetDashboardExport(
		x context.Context,
		instance string,
		identifier string,
	) (*client.Export, error)
	GetAlerts(
		x context.Context,
		p *client.GetAlertsParams,
	) (*client.AlertResult, error)
	GetSilences(
		x context.Context,
		p *client.GetSilencesParams,
	) (*client.SilenceResult, error)
	PostSilence(
		x context.Context,
		instance string,
		v client.SilenceRequest,
	) (string, error)
	DeleteSilence(
		x context.Context,
		instance string,
		identifier string,
	) error
	GetRules(
		x context.Context,
		p *client.GetRulesParams,
	) (*client.RuleResult, error)
	GetLogs(
		x context.Context,
		p *client.GetLogsParams,
	) (*client.LogResult, error)
	GetLogMetric(
		x context.Context,
		p *client.GetLogMetricParams,
	) (*client.LogMetricResult, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
