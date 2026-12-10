package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/ambiguous"
	"github.com/funtimecoding/soil/pkg/errors/unavailable"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gografanad/unit/service_tester"
	"testing"
)

func TestApplySavesEveryDashboard(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	assert.String(t, "Alfa", s.Client.SavedTitle("alfa"))
	assert.String(t, "Bravo", s.Client.SavedTitle("bravo"))
}

func TestApplyHomeDashboardSet(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	home, e := s.Client.HomeDashboard(t.Context())
	assert.FatalOnError(t, e)
	assert.String(t, "alfa", home)
}

func TestApplyHomeUnsetAfterFailedSave(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Fail(s.Client.SaveDashboard, errors.New("alfa"))
	s.Apply()
	home, e := s.Client.HomeDashboard(t.Context())
	assert.FatalOnError(t, e)
	assert.String(t, "", home)
}

func TestApplyDeletesUnnamedDashboard(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Add("delta", "Delta")
	assert.Count(t, 0, s.Apply())
	assert.Strings(t, []string{"delta"}, s.Client.Deleted())
	assert.Nil(t, s.Client.Saved("delta"))
}

func TestApplyNamedDashboardOverwritten(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Add("alfa", "Stale")
	assert.Count(t, 0, s.Apply())
	assert.Count(t, 0, s.Client.Deleted())
	assert.String(t, "Alfa", s.Client.SavedTitle("alfa"))
}

func TestApplySeveralDatasourcesWithoutDefaultAmbiguous(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddDatasource("loki-bravo", grafanaConstant.LokiType, false)
	e := s.Apply()
	assert.Count(t, 1, e)
	assert.True(t, ambiguous.Is(e[0]))
	assert.Nil(t, s.Client.Saved("alfa"))
}

func TestApplySeveralDatasourcesDefaultChosen(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddDatasource(
		"prometheus-bravo",
		grafanaConstant.PrometheusType,
		false,
	)
	assert.Count(t, 0, s.Apply())
}

func TestApplySaveFailureReported(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Add("delta", "Delta")
	s.Client.Fail(s.Client.SaveDashboard, errors.New("alfa"))
	assert.Count(t, 3, s.Apply())
	assert.Strings(t, []string{"delta"}, s.Client.Deleted())
}

func TestApplyReachedRunEndsApplying(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	s.Client.Add("delta", "Delta")
	assert.Count(t, 0, s.Apply())
	assert.Count(t, 0, s.Client.Deleted())
}

func TestApplyUnreachedGrafanaRetried(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Fail(s.Client.Datasources, unavailable.Format("alfa"))
	assert.Count(t, 1, s.Apply())
	s.Client.Fail(s.Client.Datasources, nil)
	assert.Eventually(t, func() bool { return len(s.Apply()) == 0 })
	assert.String(t, "Alfa", s.Client.SavedTitle("alfa"))
}

func TestApplyReachedFailureNotRetried(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Fail(s.Client.SaveDashboard, errors.New("alfa"))
	assert.Count(t, 3, s.Apply())
	s.Client.Fail(s.Client.SaveDashboard, nil)
	assert.Count(t, 0, s.Apply())
	assert.Nil(t, s.Client.Saved("alfa"))
}

func TestApplyAmbiguousDatasourcesNotRetried(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddDatasource("loki-bravo", grafanaConstant.LokiType, false)
	assert.Count(t, 1, s.Apply())
	assert.Count(t, 0, s.Apply())
}

func TestApplyListFailureSkipsDeletion(t *testing.T) {
	s := service_tester.New(t)
	s.Client.Add("delta", "Delta")
	s.Client.Fail(s.Client.Dashboards, errors.New("alfa"))
	assert.Count(t, 1, s.Apply())
	assert.Count(t, 0, s.Client.Deleted())
}
