package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/strings/join"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/service_tester"
	"testing"
)

func TestExportRoundTripsEverySavedDashboard(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())

	for _, identifier := range []string{"bravo", "charlie"} {
		x, e := s.Service().Export(t.Context(), identifier)
		assert.FatalOnError(t, e)
		assert.Count(t, 0, x.Dropped)
		expected := fixture.Read(
			systemConstant.GrafanaPath,
			join.Empty(identifier, constant.FileExtension),
		)
		assert.String(t, expected, x.File)
	}
}

func TestExportOrdersThresholdsByValue(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	x, e := s.Service().Export(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.Count(t, 0, x.Dropped)
	assert.StringContains(t, "thresholds: {yellow: 1, red: 3}", x.File)
}

func TestExportKeepsHome(t *testing.T) {
	s := service_tester.New(t)
	assert.Count(t, 0, s.Apply())
	x, e := s.Service().Export(t.Context(), "alfa")
	assert.FatalOnError(t, e)
	assert.StringContains(t, "home: true", x.File)
}

func TestExportBrowserEditIntoFormat(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddModel(
		fixture.Read(systemConstant.GrafanaPath, "export", "delta-browser.json"),
	)
	x, e := s.Service().Export(t.Context(), "delta")
	assert.FatalOnError(t, e)
	expected := fixture.Read(systemConstant.GrafanaPath, "export", "delta.yaml")
	assert.String(t, expected, x.File)
	assert.Strings(
		t,
		[]string{"New panel: kind gauge not in the format, left out"},
		x.Dropped,
	)
}

func TestExportReportsWhatFormatCannotKeep(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddModel(
		fixture.Read(systemConstant.GrafanaPath, "export", "echo-browser.json"),
	)
	x, e := s.Service().Export(t.Context(), "echo")
	assert.FatalOnError(t, e)
	assert.Strings(
		t,
		[]string{
			"Romeo: 2 queries, only the first kept",
			"Romeo: base color blue, written as green",
			"Tango: reads loki where the format reads prometheus",
			"Whiskey: no query, left out",
			"Sierra: height 9, the format draws 8",
			"Sierra: width 10 not quarter, third, half or full",
			"Uniform: transformations not kept",
			"Victor: transformations not kept",
		},
		x.Dropped,
	)
}

func TestExportLegacyDatasourceNameKept(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec","type":"stat",
			"datasource":"Prometheus","targets":[{"expr":"romeo"}]}]}`,
	)
	x, e := s.Service().Export(t.Context(), "papa")
	assert.FatalOnError(t, e)
	assert.Count(t, 0, x.Dropped)
	assert.StringContains(t, "- stat: Quebec\n  query: romeo\n", x.File)
}

func TestExportRowPanelsKept(t *testing.T) {
	s := service_tester.New(t)
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec","type":"row",
			"gridPos":{"x":0,"y":0,"w":24,"h":1},"panels":[{"title":"Romeo",
			"type":"stat","gridPos":{"x":0,"y":1,"w":6,"h":4},
			"targets":[{"expr":"sierra"}]}]}]}`,
	)
	x, e := s.Service().Export(t.Context(), "papa")
	assert.FatalOnError(t, e)
	assert.StringContains(t, "- stat: Romeo\n  query: sierra\n", x.File)
	assert.Strings(
		t,
		[]string{"Quebec: kind row not in the format, left out"},
		x.Dropped,
	)
}

func TestExportUnknownNotFound(t *testing.T) {
	_, e := service_tester.New(t).Service().Export(t.Context(), "echo")
	assert.True(t, not_found.Is(e))
}
