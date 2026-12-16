package face

import (
	"context"
	"github.com/funtimecoding/soil/pkg/feed"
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
	GetHistory(
		x context.Context,
		p *client.GetHistoryParams,
	) ([]client.HistoryRecord, error)
	HistoryFeed(
		x context.Context,
		after uint,
		limit int,
	) (*feed.Page[client.HistoryRecord], error)
	GetHistoryRecent(
		x context.Context,
		p *client.GetHistoryRecentParams,
	) ([]client.HistoryRecord, error)
	GetHistoryTop(
		x context.Context,
		p *client.GetHistoryTopParams,
	) ([]client.HistoryTop, error)
	GetHistoryStatus(x context.Context) (*client.HistoryStatus, error)
	Reachable(x context.Context) error
	Address() string
	Close()
}
