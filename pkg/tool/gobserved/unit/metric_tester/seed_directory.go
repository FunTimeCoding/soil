package metric_tester

import (
	"github.com/funtimecoding/soil/pkg/prometheus/query_result"
	"github.com/funtimecoding/soil/pkg/prometheus/rule"
	"github.com/funtimecoding/soil/pkg/tool/gobserved/constant"
	"github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

func (o *Tester) SeedDirectory() {
	o.t.Helper()
	c := o.Alfa()
	c.SeedResult(
		constant.DirectoryQuery,
		query_result.New(
			model.Vector{
				sample("alfa", "bravo", "echo"),
				sample("alfa", "bravo", "charlie_total"),
				sample("alfa", "bravo", "delta_seconds_bucket"),
				sample("alfa", "kilo", "lima"),
				sample("foxtrot", "", "golf"),
			},
			nil,
			nil,
		),
	)
	scraped := map[string]string{"job": "alfa", "namespace": "bravo"}
	c.SeedTargetsMetadata(
		v1.MetricMetadata{
			Target: scraped,
			Metric: "charlie_total",
			Type:   v1.MetricTypeCounter,
			Help:   "Charlie help",
		},
		v1.MetricMetadata{
			Target: scraped,
			Metric: "delta_seconds",
			Type:   v1.MetricTypeHistogram,
			Help:   "Delta help",
		},
	)
	c.SeedMetadata(
		"golf",
		v1.Metadata{Type: v1.MetricTypeGauge, Help: "Golf help"},
	)
	group := &v1.RuleGroup{Name: "india"}
	c.SeedRule(
		rule.NewAlert(&v1.AlertingRule{Name: "Hotel", Query: "hotel"}, group),
	)
	c.SeedRule(
		rule.NewRecord(
			&v1.RecordingRule{Name: "juliet", Query: "juliet"},
			group,
		),
	)
	c.SeedSelected("hotel", "charlie_total", "golf")
	c.SeedSelected("juliet", "golf")
}
