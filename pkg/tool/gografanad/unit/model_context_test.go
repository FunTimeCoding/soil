package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/unit/base"
	"testing"
)

func TestModelContextListsTools(t *testing.T) {
	assert.Strings(
		t,
		[]string{
			"get_dashboard",
			"get_dashboard_export",
			"get_dashboard_queries",
			"list_dashboards",
		},
		base.New(t).Tools().ToolNames(),
	)
}

func TestModelContextListsDashboards(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	listed := s.Tools().MustCallTool(constant.ListDashboards, map[string]any{})
	assert.StringContains(t, `"identifier": "charlie"`, listed)
	assert.StringContains(t, `"edited_by": "bravo"`, listed)
}

func TestModelContextGetsDashboard(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	d := s.Tools().MustCallTool(
		constant.GetDashboard,
		map[string]any{generativeConstant.ParameterIdentifier: "alfa"},
	)
	assert.StringContains(t, `"git": {`, d)
	assert.StringContains(t, `"grafana": {`, d)
	assert.StringContains(t, `"title": "Alfa"`, d)
}

func TestModelContextGetsQueries(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	queries := s.Tools().MustCallTool(
		constant.GetDashboardQueries,
		map[string]any{generativeConstant.ParameterIdentifier: "bravo"},
	)
	assert.StringContains(t, "Golf Lines", queries)
}

func TestModelContextExportsDashboard(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	x := s.Tools().MustCallToolNotation(
		constant.GetDashboardExport,
		map[string]any{generativeConstant.ParameterIdentifier: "bravo"},
	)
	assert.StringContains(t, "logs: Golf Lines", x["file"].(string))
	assert.Count(t, 0, x["dropped"].([]any))
}

func TestModelContextUnknownDashboardNamed(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	said := s.Tools().MustCallToolError(
		constant.GetDashboard,
		map[string]any{generativeConstant.ParameterIdentifier: "echo"},
	)
	assert.StringContains(t, "echo", said)
	assert.Count(t, 0, s.Reporter.Events())
}

func TestModelContextEmptyIdentifierRefused(t *testing.T) {
	said := base.New(t).Tools().MustCallToolError(
		constant.GetDashboardExport,
		map[string]any{generativeConstant.ParameterIdentifier: ""},
	)
	assert.String(t, "identifier is required", said)
}
