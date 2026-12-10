package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/grafana/face"
	"github.com/funtimecoding/soil/pkg/grafana/mock_client"
	"github.com/funtimecoding/soil/pkg/grafana/unit/grafana_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"net/http"
	"testing"
)

func TestClientAndMockHoldFace(t *testing.T) {
	s := upstream_server.New(t)
	clients := []face.GrafanaClient{
		grafana_tester.New(t).Client(s.URL),
		mock_client.New(),
	}
	assert.Count(t, 2, clients)
}

func TestDashboardsReadFromSearch(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`[{"uid":"alfa","title":"Alfa"}]`),
	)
	d, e := grafana_tester.New(t).Client(s.URL).Dashboards(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, d)
	assert.String(t, "alfa", d[0].Identifier)
	assert.String(t, "Alfa", d[0].Title)
	assert.String(t, "/api/search", s.Last().URL.Path)
	assert.String(t, "dash-db", s.Last().URL.Query().Get("type"))
	assert.String(t, "Bearer alfa", s.Last().Header.Get("Authorization"))
}

func TestSaveDashboardOverwrites(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"status":"success","uid":"alfa"}`),
	)
	assert.FatalOnError(
		t,
		grafana_tester.New(t).Client(s.URL).SaveDashboard(
			t.Context(),
			map[string]any{"uid": "alfa"},
			"delta",
		),
	)
	assert.String(t, "/api/dashboards/db", s.Last().URL.Path)
	body := s.LastBody()
	assert.StringContains(t, `"overwrite":true`, body)
	assert.StringContains(t, `"folderUid":"delta"`, body)
}

func TestHomeDashboardReadsOrganisationPreference(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"homeDashboardUID":"alfa","theme":""}`),
	)
	home, e := grafana_tester.New(t).Client(s.URL).HomeDashboard(t.Context())
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", home)
	assert.String(t, "/api/org/preferences", s.Last().URL.Path)
}

func TestMissingDashboardNotFound(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNotFound),
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"message":"Dashboard not found"}`),
	)
	e := grafana_tester.New(t).Client(s.URL).DeleteDashboard(
		t.Context(),
		"delta",
	)
	assert.True(t, not_found.Is(e))
	assert.StringContains(t, "Dashboard not found", e.Error())
}

func TestUnavailableGrafanaUnavailable(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusServiceUnavailable),
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"message":"starting"}`),
	)
	_, e := grafana_tester.New(t).Client(s.URL).Datasources(t.Context())
	assert.True(t, unavailable.Is(e))
}

func TestUnknownStatusUnexpected(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusTeapot),
		upstream_server.WithObject(),
		upstream_server.WithAnswer(`{"message":"alfa"}`),
	)
	e := grafana_tester.New(t).Client(s.URL).Reachable(t.Context())
	assert.True(t, unexpected.Is(e))
}
