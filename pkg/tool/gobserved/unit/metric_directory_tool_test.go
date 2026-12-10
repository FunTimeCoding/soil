package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/unit/base"
	"testing"
)

func TestModelContextDirectorySummaryWithoutJob(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
	s.Metric.SeedDirectory()
	said := s.Tools().MustCallTool(constant.MetricDirectory, map[string]any{})
	assert.StringContains(t, `"job": "foxtrot"`, said)
	assert.StringContains(t, `"used": 1`, said)
	assert.StringNotContains(t, "Charlie help", said)
}

func TestModelContextDirectoryMetricsOfJob(t *testing.T) {
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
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
	s := base.New(t, base.WithoutGrafana(), base.WithMetric())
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
