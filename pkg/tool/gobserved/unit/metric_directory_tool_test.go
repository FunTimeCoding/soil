package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	inventoryConstant "github.com/funtimecoding/soil/pkg/inventory/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/metric_tester"
	"testing"
)

func TestModelContextDirectorySummaryWithoutJob(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithMetric())
	s.Metric.SeedDirectory()
	said := s.Tools().MustCallTool(constant.MetricDirectory, map[string]any{})
	assert.StringContains(t, `"job": "foxtrot"`, said)
	assert.StringContains(t, `"used": 1`, said)
	assert.StringNotContains(t, "Charlie help", said)
}

func TestModelContextDirectoryNamesDashboardUsers(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Grafana.Reads = map[string]string{"prometheus-alfa": "alfa"}
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":{"type":"prometheus","uid":"prometheus-alfa"},
			"targets":[{"expr":"romeo"}]}]}`,
	)
	s.Metric.SeedDirectory()
	s.Metric.Alfa().SeedSelected("romeo", "echo")
	c := s.Tools()
	c.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)
	said := c.MustCallTool(
		constant.MetricDirectory,
		map[string]any{constant.JobParameter: "alfa"},
	)
	assert.StringContains(t, `"dash november/Papa"`, said)
}

func TestModelContextDirectoryLeavesOtherInstancesDashboards(t *testing.T) {
	s := base.New(
		t,
		base.WithMetric(metric_tester.WithInstances("alfa", "bravo")),
	)
	s.Grafana.Reads = map[string]string{"prometheus-alfa": "bravo"}
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":{"type":"prometheus","uid":"prometheus-alfa"},
			"targets":[{"expr":"romeo"}]}]}`,
	)
	s.Metric.SeedDirectory()
	s.Metric.Alfa().SeedSelected("romeo", "echo")
	c := s.Tools()
	c.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)
	said := c.MustCallTool(
		constant.MetricDirectory,
		map[string]any{constant.JobParameter: "alfa"},
	)
	assert.StringNotContains(t, "Papa", said)
}

func TestModelContextDirectorySummaryListsUnresolved(t *testing.T) {
	s := base.New(t, base.WithMetric())
	s.Client.AddModel(
		`{"uid":"papa","title":"Papa","panels":[{"title":"Quebec",
			"datasource":"$datasource","targets":[{"expr":"romeo"}]}]}`,
	)
	s.Metric.SeedDirectory()
	c := s.Tools()
	c.MustCallTool(
		inventoryConstant.UseInstance,
		map[string]any{inventoryConstant.InstanceParameter: "alfa"},
	)
	said := c.MustCallTool(constant.MetricDirectory, map[string]any{})
	assert.StringContains(t, `"targets": [`, said)
	assert.StringContains(t, `"dashboard": "Papa"`, said)
	assert.StringContains(
		t,
		`"reason": "datasource variable $datasource"`,
		said,
	)
}

func TestModelContextDirectorySummaryMarksOwnAndFavourite(t *testing.T) {
	s := base.New(
		t,
		base.WithSkipGrafana(),
		base.WithMetric(
			metric_tester.WithOwn("bravo"),
			metric_tester.WithFavourites("foxtrot"),
		),
	)
	s.Metric.SeedDirectory()
	said := s.Tools().MustCallTool(constant.MetricDirectory, map[string]any{})
	assert.StringContains(t, `"own": true`, said)
	assert.StringContains(t, `"favourite": true`, said)
}

func TestModelContextDirectoryMetricsOfJob(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithMetric())
	s.Metric.SeedDirectory()
	said := s.Tools().MustCallTool(
		constant.MetricDirectory,
		map[string]any{constant.JobParameter: "alfa"},
	)
	assert.StringContains(t, "Charlie help", said)
	assert.StringContains(t, `"alert Hotel"`, said)
	assert.StringContains(t, "lima", said)
	assert.StringNotContains(t, "golf", said)
}

func TestModelContextDirectoryNamespaceNarrowsJob(t *testing.T) {
	s := base.New(t, base.WithSkipGrafana(), base.WithMetric())
	s.Metric.SeedDirectory()
	said := s.Tools().MustCallTool(
		constant.MetricDirectory,
		map[string]any{
			constant.JobParameter:       "alfa",
			constant.NamespaceParameter: "kilo",
		},
	)
	assert.StringContains(t, "lima", said)
	assert.StringNotContains(t, "Charlie help", said)
}
