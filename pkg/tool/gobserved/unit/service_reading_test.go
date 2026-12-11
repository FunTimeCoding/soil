package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/service_tester"
	"testing"
)

func TestDashboardsListBothSides(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	s.Client.Add("delta", "Delta")
	l, e := s.Service().Dashboards(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 4, l)
	assert.String(t, "alfa", l[0].Identifier)
	assert.True(t, l[0].InGit)
	assert.True(t, l[0].InGrafana)
	assert.False(t, l[0].EditedOutside)
	assert.String(t, "bravo", l[0].EditedBy)
	assert.String(t, "delta", l[3].Identifier)
	assert.False(t, l[3].InGit)
	assert.True(t, l[3].InGrafana)
	assert.True(t, l[3].EditedOutside)
}

func TestDashboardsBeforeApplyOnlyInGit(t *testing.T) {
	l, e := service_tester.New(t).Service().Dashboards(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 3, l)
	assert.True(t, l[0].InGit)
	assert.False(t, l[0].InGrafana)
	assert.String(t, "Alfa", l[0].Title)
}

func TestDashboardEditedInBrowserOutside(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	s.Client.Add("alfa", "Alfa")
	l, e := s.Service().Dashboards(t.Context())
	assert.FatalOnError(t, e)
	assert.True(t, l[0].EditedOutside)
	assert.String(t, "charlie", l[0].EditedBy)
}

func TestDashboardPairBothSides(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	p, e := s.Service().Dashboard(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.FatalNotNil(t, p.Git)
	assert.String(t, "Alfa", p.Git.Title)
	assert.Any(t, "Alfa", p.Grafana[grafanaConstant.TitleKey])
}

func TestDashboardOnlyInGitWithoutGrafana(t *testing.T) {
	p, e := service_tester.New(t).Service().Dashboard(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.NotNil(t, p.Git)
	assert.Nil(t, p.Grafana)
}

func TestDashboardOnlyInGrafanaWithoutGit(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Add("delta", "Delta")
	p, e := s.Service().Dashboard(t.Context(), "delta")
	assert.FatalOnError(t, e)
	assert.Nil(t, p.Git)
	assert.Any(t, "Delta", p.Grafana[grafanaConstant.TitleKey])
}

func TestDashboardUnknownNotFound(t *testing.T) {
	_, e := service_tester.New(t).Service().Dashboard(t.Context(), "echo")
	assert.True(t, not_found.Is(e))
}

func TestQueriesFromGrafanaModel(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	q, e := s.Service().Queries(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 5, q)
	assert.String(t, "Bravo Count", q[0].Title)
	assert.String(t, "stat", q[0].Kind)
	assert.String(t, "sum(bravo_total)", q[0].Query)
	assert.String(t, "table", q[4].Kind)
}

func TestQueriesWalkCollapsedRows(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec","type":"row",
			"panels":[{"title":"Romeo","type":"stat","datasource":"Prometheus",
			"targets":[{"expr":"sierra"}]}]}]}`,
	)
	q, e := s.Service().Queries(t.Context(), "papa")
	assert.FatalOnError(t, e)
	assert.Count(t, 1, q)
	assert.String(t, "Romeo", q[0].Title)
	assert.String(t, "sierra", q[0].Query)
}

func TestQueriesUnknownNotFound(t *testing.T) {
	_, e := service_tester.New(t).Service().Queries(t.Context(), "alfa")
	assert.True(t, not_found.Is(e))
}
