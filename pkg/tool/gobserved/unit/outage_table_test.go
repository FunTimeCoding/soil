package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/outage_server"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestToolsOnGrafanaOutage(t *testing.T) {
	outage_tester.New(t).Tools(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Grafana()
		},
		webConstant.OutageElsewhere,
		outage_server.Reaching(constant.DashboardTools),
		outage_server.RangeStart(),
	)
}

func TestOperationsOnGrafanaOutage(t *testing.T) {
	spec, e := server.GetSpec()
	assert.FatalOnError(t, e)
	outage_tester.New(t).Operations(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Grafana()
		},
		spec,
		webConstant.OutageReaches,
		outage_server.Elsewhere(
			constant.AlertOperations,
			constant.RuleOperations,
			constant.LogOperations,
			constant.HistoryOperations,
		),
		map[string]string{"identifier": "echo"},
		map[string]string{"PostSilence": constant.FixtureSilenceBody},
	)
}

func TestOperationsOnAlertmanagerOutage(t *testing.T) {
	spec, e := server.GetSpec()
	assert.FatalOnError(t, e)
	outage_tester.New(t).Operations(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Alertmanager(
				constant.AlertmanagerPeer,
			)
		},
		spec,
		webConstant.OutageReaches,
		outage_server.Elsewhere(
			constant.DashboardOperations,
			constant.RuleOperations,
			constant.LogOperations,
			constant.HistoryOperations,
		),
		map[string]string{"identifier": "echo"},
		map[string]string{"PostSilence": constant.FixtureSilenceBody},
	)
}

func TestOperationsOnPrometheusOutage(t *testing.T) {
	spec, e := server.GetSpec()
	assert.FatalOnError(t, e)
	outage_tester.New(t).Operations(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Prometheus()
		},
		spec,
		webConstant.OutageElsewhere,
		outage_server.Reaching(constant.RuleOperations),
		map[string]string{"identifier": "echo"},
		map[string]string{"PostSilence": constant.FixtureSilenceBody},
	)
}

func TestToolsOnPrometheusOutage(t *testing.T) {
	outage_tester.New(t).Tools(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Prometheus()
		},
		webConstant.OutageElsewhere,
		outage_server.Reaching(
			constant.MetricTools,
			[]string{constant.ListAlerts, constant.CreateSilence},
		),
		outage_server.RangeStart(),
	)
}

func TestToolsOnAlertmanagerOutage(t *testing.T) {
	outage_tester.New(t).Tools(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Alertmanager(
				constant.AlertmanagerPeer,
			)
		},
		webConstant.OutageElsewhere,
		outage_server.Reaching(
			[]string{
				constant.ListAlerts,
				constant.ListSilences,
				constant.CreateSilence,
				constant.DeleteSilence,
				constant.GetStatus,
			},
		),
		outage_server.RangeStart(),
	)
}

func TestToolsOnAlertingPrometheusOutage(t *testing.T) {
	outage_tester.New(t).Tools(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Alertmanager(constant.PrometheusPeer)
		},
		webConstant.OutageElsewhere,
		outage_server.Reaching(
			constant.MetricTools,
			[]string{constant.ListAlerts, constant.CreateSilence},
		),
		outage_server.RangeStart(),
	)
}

func TestOperationsOnLokiOutage(t *testing.T) {
	spec, e := server.GetSpec()
	assert.FatalOnError(t, e)
	outage_tester.New(t).Operations(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Loki()
		},
		spec,
		webConstant.OutageElsewhere,
		outage_server.Reaching(constant.LogOperations),
		map[string]string{"identifier": "echo"},
		map[string]string{"PostSilence": constant.FixtureSilenceBody},
	)
}

func TestToolsOnLokiOutage(t *testing.T) {
	outage_tester.New(t).Tools(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r).Loki()
		},
		webConstant.OutageElsewhere,
		outage_server.Reaching(constant.LogTools),
		nil,
	)
}
