package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/grafana/reading"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/notation"
	"testing"
)

func TestDatasourceReadsObject(t *testing.T) {
	var v request.Datasource
	notation.MustDecodeBytes(
		[]byte(`{"type":"prometheus","uid":"india"}`),
		&v,
		false,
	)
	assert.String(t, "prometheus", v.Type)
	assert.String(t, "india", v.Reference())
	assert.False(t, v.Variable())
}

func TestDatasourceReadsName(t *testing.T) {
	var v request.Datasource
	notation.MustDecodeBytes([]byte(`"Prometheus"`), &v, false)
	assert.String(t, "", v.Type)
	assert.String(t, "Prometheus", v.Reference())
}

func TestDatasourceVariableEitherForm(t *testing.T) {
	var named request.Datasource
	notation.MustDecodeBytes([]byte(`"${DS_PROMETHEUS}"`), &named, false)
	assert.True(t, named.Variable())
	var object request.Datasource
	notation.MustDecodeBytes(
		[]byte(`{"type":"prometheus","uid":"$datasource"}`),
		&object,
		false,
	)
	assert.True(t, object.Variable())
}

func TestDatasourceNameNeverWritten(t *testing.T) {
	assert.String(
		t,
		`{"type":"prometheus","uid":"india"}`,
		string(
			notation.Marshal(
				request.NewDatasource(constant.PrometheusType, "india"),
			),
		),
	)
}

func TestPanelSourceFromQueryWhenMixed(t *testing.T) {
	var d request.Dashboard
	notation.MustDecodeBytes(
		[]byte(
			`{"panels":[{"datasource":{"uid":"-- Mixed --"},"targets":[
			{"expr":"a","datasource":{"type":"prometheus","uid":"juliet"}},
			{"expr":"b","datasource":{"type":"loki","uid":"kilo"}}]}]}`,
		),
		&d,
		false,
	)
	p := d.Panels[0]
	assert.String(t, "juliet", reading.Source(p, p.Targets[0]).Reference())
	assert.String(t, "kilo", reading.Source(p, p.Targets[1]).Reference())
}

func TestPanelSourceFromPanelOtherwise(t *testing.T) {
	var d request.Dashboard
	notation.MustDecodeBytes(
		[]byte(
			`{"panels":[{"datasource":"Prometheus","targets":[
			{"expr":"a","datasource":{"uid":"lima"}}]},{"targets":[{"expr":"b"}]}]}`,
		),
		&d,
		false,
	)
	first := d.Panels[0]
	assert.String(
		t,
		"Prometheus",
		reading.Source(first, first.Targets[0]).Reference(),
	)
	second := d.Panels[1]
	assert.Nil(t, reading.Source(second, second.Targets[0]))
}

func TestPanelsFollowTheirRow(t *testing.T) {
	var d request.Dashboard
	notation.MustDecodeBytes(
		[]byte(
			`{"panels":[{"title":"echo"},{"title":"foxtrot","type":"row",
			"panels":[{"title":"golf"}]},{"title":"hotel"}]}`,
		),
		&d,
		false,
	)
	var titles []string

	for _, p := range reading.Panels(&d) {
		titles = append(titles, p.Title)
	}

	assert.Strings(t, []string{"echo", "foxtrot", "golf", "hotel"}, titles)
}
