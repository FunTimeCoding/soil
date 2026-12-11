package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/service_tester"
	"testing"
)

func TestUsageOwnDashboardsReadPairedInstance(t *testing.T) {
	o := service_tester.New(t)
	assert.Count(t, 0, o.Apply())
	used, missed := o.Usage()
	assert.Count(t, 0, missed)
	assert.Count(t, 9, used)
	assert.String(t, "november", used[0].Instance)
	assert.String(t, "dash", used[0].User.Kind)
	assert.String(t, "Alfa", used[0].User.Name)
	assert.String(t, "november", used[0].User.Instance)
	assert.String(t, "Bravo Count", used[0].Panel)
	assert.String(t, "sum(bravo_total)", used[0].Query)
}

func TestUsageLogsPanelNotCounted(t *testing.T) {
	o := service_tester.New(t)
	assert.Count(t, 0, o.Apply())
	used, _ := o.Usage()

	for _, u := range used {
		assert.True(t, u.User.Name != "Bravo")
	}
}

func TestUsageUnpairedUnboundUnresolved(t *testing.T) {
	o := service_tester.New(t).Unpaired()
	assert.Count(t, 0, o.Apply())
	used, missed := o.Usage()
	assert.Count(t, 0, used)
	assert.Count(t, 9, missed)
	assert.String(t, "november", missed[0].Instance)
	assert.String(t, "Alfa", missed[0].Dashboard)
	assert.String(t, "Bravo Count", missed[0].Panel)
	assert.String(
		t,
		"datasource prometheus-alfa bound to no instance",
		missed[0].Reason,
	)
}

func TestUsageBoundDatasourceReadsNamedInstance(t *testing.T) {
	o := service_tester.New(t).Unpaired()
	o.Grafana.Reads = map[string]string{"prometheus-alfa": "oscar"}
	assert.Count(t, 0, o.Apply())
	used, missed := o.Usage()
	assert.Count(t, 0, missed)
	assert.Count(t, 9, used)
	assert.String(t, "oscar", used[0].Instance)
	assert.String(t, "november", used[0].User.Instance)
}

func TestUsageLegacyNameResolved(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddNamedDatasource(
		"victor",
		"Victor",
		grafanaConstant.PrometheusType,
	)
	o.Grafana.Reads = map[string]string{"victor": "whiskey"}
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":"Victor","targets":[{"expr":"romeo"}]}]}`,
	)
	used, missed := o.Usage()
	assert.Count(t, 0, missed)
	assert.Count(t, 1, used)
	assert.String(t, "whiskey", used[0].Instance)
	assert.String(t, "romeo", used[0].Query)
}

func TestUsageEmptyQuerySkipped(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"targets":[{"refId":"A"}]}]}`,
	)
	used, missed := o.Usage()
	assert.Count(t, 0, used)
	assert.Count(t, 0, missed)
}

func TestUsageMissingDatasourceReadsDefault(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"targets":[{"expr":"romeo"}]}]}`,
	)
	used, missed := o.Usage()
	assert.Count(t, 0, missed)
	assert.Count(t, 1, used)
	assert.String(t, "november", used[0].Instance)
}

func TestUsageVariableDatasourceUnresolved(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":"${DS_PROMETHEUS}","targets":[{"expr":"romeo"}]}]}`,
	)
	used, missed := o.Usage()
	assert.Count(t, 0, used)
	assert.Count(t, 1, missed)
	assert.String(t, "datasource variable ${DS_PROMETHEUS}", missed[0].Reason)
}

func TestUsageUnknownDatasourceUnresolved(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":{"type":"prometheus","uid":"sierra"},
			"targets":[{"expr":"romeo"}]}]}`,
	)
	_, missed := o.Usage()
	assert.Count(t, 1, missed)
	assert.String(t, "datasource sierra not in grafana", missed[0].Reason)
}

func TestUsageMixedPanelPerQuery(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":{"type":"datasource","uid":"-- Mixed --"},"targets":[
			{"expr":"romeo","datasource":{"type":"prometheus","uid":"prometheus-alfa"}},
			{"expr":"{app=\"tango\"}","datasource":{"type":"loki","uid":"loki-alfa"}},
			{"expr":"uniform"}]}]}`,
	)
	used, missed := o.Usage()
	assert.Count(t, 0, missed)
	assert.Count(t, 2, used)
	assert.String(t, "romeo", used[0].Query)
	assert.String(t, "uniform", used[1].Query)
}

func TestUsageRowPanelsRead(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec","type":"row",
			"panels":[{"title":"Romeo","targets":[{"expr":"sierra"}]}]}]}`,
	)
	used, _ := o.Usage()
	assert.Count(t, 1, used)
	assert.String(t, "Romeo", used[0].Panel)
}

func TestUsageMacrosReplaced(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec","targets":[
			{"expr":"rate(romeo{instance=~\"$instance\"}[$__rate_interval])"},
			{"expr":"increase(sierra[${__range}])"},
			{"expr":"rate(tango[$interval])"},
			{"expr":"max_over_time(uniform[1h:$__interval])"}]}]}`,
	)
	used, _ := o.Usage()
	assert.Count(t, 4, used)
	assert.String(t, `rate(romeo{instance=~"$instance"}[5m])`, used[0].Query)
	assert.String(t, "increase(sierra[5m])", used[1].Query)
	assert.String(t, "rate(tango[5m])", used[2].Query)
	assert.String(t, "max_over_time(uniform[1h:5m])", used[3].Query)
}

func TestUsageUnreadableGrafanaUnresolved(t *testing.T) {
	o := service_tester.New(t)
	o.Client.Fail(o.Client.Datasources, errors.New("uniform"))
	used, missed := o.Usage()
	assert.Count(t, 0, used)
	assert.Count(t, 1, missed)
	assert.String(t, "november", missed[0].Instance)
	assert.StringContains(t, "uniform", missed[0].Reason)
}
