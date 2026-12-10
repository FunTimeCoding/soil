package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	grafanaConstant "github.com/funtimecoding/soil/pkg/grafana/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/service_tester"
	"testing"
)

func TestApplyGuestWritesIntoFolder(t *testing.T) {
	s := service_tester.New(t).Guest()
	assert.Count(t, 0, s.Apply())
	assert.String(t, "folder-Mike", s.Client.Placed("alfa"))
	assert.String(t, "folder-Mike", s.Client.Placed("bravo"))
}

func TestApplyGuestFolderReused(t *testing.T) {
	s := service_tester.New(t).Guest()
	_, e := s.Client.CreateFolder(t.Context(), constant.FixtureFolder)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, s.Apply())
	f, g := s.Client.Folders(t.Context())
	assert.FatalOnError(t, g)
	assert.Count(t, 1, f)
}

func TestApplyGuestForeignDashboardKept(t *testing.T) {
	s := service_tester.New(t).Guest()
	s.Client.Add("delta", "Delta")
	assert.Count(t, 0, s.Apply())
	assert.Count(t, 0, s.Client.Deleted())
	assert.NotNil(t, s.Client.Saved("delta"))
}

func TestApplyGuestOwnDashboardDeleted(t *testing.T) {
	s := service_tester.New(t).Guest()
	s.SeedTagged("echo")
	assert.Count(t, 0, s.Apply())
	assert.Strings(t, []string{"echo"}, s.Client.Deleted())
}

func TestApplyGuestHomeUnset(t *testing.T) {
	s := service_tester.New(t).Guest()
	assert.Count(t, 0, s.Apply())
	home, e := s.Client.HomeDashboard(t.Context())
	assert.FatalOnError(t, e)
	assert.String(t, "", home)
}

func TestApplyOwnedTagsEveryDashboard(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	assert.Any(
		t,
		[]any{"gobserved"},
		s.Client.Saved("alfa")[grafanaConstant.TagsKey],
	)
}

func TestApplyReadOnlyWritesNothing(t *testing.T) {
	s := service_tester.New(t).ReadOnly()
	s.SeedTagged("echo")
	assert.Count(t, 0, s.Apply())
	assert.Nil(t, s.Client.Saved("alfa"))
	assert.Count(t, 0, s.Client.Deleted())
}

func TestApplyNamedDatasourceChosen(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddDatasource("loki-bravo", grafanaConstant.LokiType, false)
	s.Grafana.Datasources = map[string]string{
		grafanaConstant.LokiType: "loki-bravo",
	}
	assert.Count(t, 0, s.Apply())
	assert.StringContains(t, "loki-bravo", s.SavedModel("bravo"))
}

func TestApplyUnusedAmbiguousTypeIgnored(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddDatasource("india", "elasticsearch", false)
	s.Client.AddDatasource("juliet", "elasticsearch", false)
	assert.Count(t, 0, s.Apply())
}
