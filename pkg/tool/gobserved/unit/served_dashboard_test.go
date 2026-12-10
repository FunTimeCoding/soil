package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestServedDashboardsRoundTrip(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	l, e := s.DaemonClient().GetDashboards(t.Context(), "")
	assert.FatalOnError(t, e)
	assert.Count(t, 3, l)
	assert.String(t, "alfa", l[0].Identifier)
	assert.FatalNotNil(t, l[0].EditedBy)
	assert.String(t, "bravo", *l[0].EditedBy)
}

func TestServedDashboardRoundTrip(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	d, e := s.DaemonClient().GetDashboard(
		t.Context(),
		constant.FixtureInstance,
		"alfa",
	)
	assert.FatalOnError(t, e)
	assert.FatalNotNil(t, d.Git)
	assert.String(t, "Alfa", d.Git.Title)
	assert.Count(t, 5, d.Git.Panels)
	assert.FatalNotNil(t, d.Grafana)
	assert.Any(t, "Alfa", (*d.Grafana)[grafanaConstant.TitleKey])
}

func TestServedQueriesRoundTrip(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	q, e := s.DaemonClient().GetDashboardQueries(t.Context(), "", "alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 5, q)
}

func TestServedExportRoundTrip(t *testing.T) {
	s := base.New(t)
	assert.Count(t, 0, s.Apply())
	x, e := s.DaemonClient().GetDashboardExport(t.Context(), "", "bravo")
	assert.FatalOnError(t, e)
	assert.StringContains(t, "logs: Golf Lines", x.File)
	assert.Count(t, 0, x.Dropped)
}

func TestServedUnknownDashboardNotFound(t *testing.T) {
	_, e := base.New(t).DaemonClient().GetDashboard(t.Context(), "", "echo")
	assert.True(t, not_found.Is(e))
}

func TestServedUnknownQueriesNotFound(t *testing.T) {
	_, e := base.New(t).DaemonClient().GetDashboardQueries(
		t.Context(),
		"",
		"echo",
	)
	assert.True(t, not_found.Is(e))
}

func TestServedUnknownInstanceNotFound(t *testing.T) {
	_, e := base.New(t).DaemonClient().GetDashboards(t.Context(), "foxtrot")
	assert.True(t, not_found.Is(e))
	assert.StringContains(t, "foxtrot", e.Error())
}
