package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/prometheus/constant"
	"github.com/funtimecoding/soil/pkg/prometheus/unit/prometheus_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"testing"
)

func TestSelectedMetricsFromParsedQuery(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureParsedQuery),
	)
	names, e := prometheus_tester.New(t, s.URL).SelectedMetrics(
		t.Context(),
		"rate(charlie_total[5m]) / (bravo_total + alfa * alfa)",
	)
	assert.FatalOnError(t, e)
	assert.Strings(t, []string{"alfa", "bravo_total", "charlie_total"}, names)
	assert.String(t, "/api/v1/parse_query", s.Last().URL.Path)
	assert.String(
		t,
		"rate(charlie_total[5m]) / (bravo_total + alfa * alfa)",
		s.Last().URL.Query().Get("query"),
	)
}

func TestTargetsMetadataPerTarget(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithObject(),
		upstream_server.WithAnswer(constant.FixtureTargetsMetadata),
	)
	m, e := prometheus_tester.New(t, s.URL).TargetsMetadata(t.Context())
	assert.FatalOnError(t, e)
	assert.Count(t, 1, m)
	assert.String(t, "alfa", m[0].Target["job"])
	assert.String(t, "charlie_total", m[0].Metric)
	assert.String(t, "Delta", m[0].Help)
	assert.String(t, "/api/v1/targets/metadata", s.Last().URL.Path)
}
