package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/grafana/request"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/external/grafana_dashboard"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/dashboard_tester"
	"testing"
)

func TestModelStatsAndTableMatchExpected(t *testing.T) {
	dashboard_tester.New(t).AssertModel("alfa")
}

func TestModelLogsMatchExpected(t *testing.T) {
	dashboard_tester.New(t).AssertModel("bravo")
}

func TestModelSeriesMatchExpected(t *testing.T) {
	dashboard_tester.New(t).AssertModel("charlie")
}

func TestModelStatsShareFirstRow(t *testing.T) {
	p := dashboard_tester.New(t).Model("alfa").Panels[3].Position
	assert.Integer(t, 18, p.X)
	assert.Integer(t, 0, p.Y)
	assert.Integer(t, 6, p.Width)
	assert.Integer(t, 4, p.Height)
}

func TestModelTableStartsNextRow(t *testing.T) {
	p := dashboard_tester.New(t).Model("alfa").Panels[4].Position
	assert.Integer(t, 0, p.X)
	assert.Integer(t, 4, p.Y)
	assert.Integer(t, 24, p.Width)
	assert.Integer(t, 8, p.Height)
}

func TestModelThresholdsAscend(t *testing.T) {
	steps := dashboard_tester.New(t).Model(
		"alfa",
	).Panels[0].FieldConfiguration.Defaults.Thresholds.Steps
	assert.Count(t, 3, steps)
	assert.String(t, "green", steps[0].Color)
	assert.Nil(t, steps[0].Value)
	assert.String(t, "yellow", steps[1].Color)
	assert.Float(t, 1, *steps[1].Value)
	assert.String(t, "red", steps[2].Color)
	assert.Float(t, 3, *steps[2].Value)
}

func TestModelUnitWithoutThresholds(t *testing.T) {
	d := dashboard_tester.New(t).Model("alfa").Panels[3].FieldConfiguration
	assert.String(t, "percent", d.Defaults.Unit)
	assert.Nil(t, d.Defaults.Thresholds)
}

func TestModelPlainStatWithoutFieldConfiguration(t *testing.T) {
	assert.Nil(
		t,
		dashboard_tester.New(t).Model("alfa").Panels[1].FieldConfiguration,
	)
}

func TestModelColumnsInFileOrder(t *testing.T) {
	p := dashboard_tester.New(t).Model("alfa").Panels[4]
	assert.String(t, "table", p.Type)
	assert.True(t, p.Targets[0].Instant)
	filter, okay := p.Transformations[0].Options.(*request.FilterOptions)
	assert.True(t, okay)
	assert.Strings(t, []string{"zulu", "alfa", "mike"}, filter.Include.Names)
	organize, okay := p.Transformations[1].Options.(*request.OrganizeOptions)
	assert.True(t, okay)
	assert.Integer(t, 0, organize.Index["zulu"])
	assert.Integer(t, 2, organize.Index["mike"])
	assert.String(t, "Alfa", organize.Rename["alfa"])
}

func TestModelStatReadsPrometheus(t *testing.T) {
	s := dashboard_tester.New(t).Model("alfa").Panels[0].Datasource
	assert.String(t, "prometheus", s.Type)
	assert.String(t, "prometheus-alfa", s.Identifier)
}

func TestModelLogsReadLoki(t *testing.T) {
	p := dashboard_tester.New(t).Model("bravo").Panels[0]
	assert.String(t, "logs", p.Type)
	assert.String(t, "loki-alfa", p.Datasource.Identifier)
	assert.Integer(t, 24, p.Position.Height)
}

func TestModelMissingDatasourceNotConfigured(t *testing.T) {
	_, e := grafana_dashboard.Expand(
		dashboard_tester.New(t).Dashboard("bravo"),
		map[string]*request.Datasource{},
	)
	assert.True(t, not_configured.Is(e))
}
